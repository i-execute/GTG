package client

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

func TestRPCQueueCancellation(t *testing.T) {
	for _, mode := range []struct {
		name                string
		stream, initialized bool
	}{
		{"continuous", true, true}, {"initializing", true, false}, {"synchronous", false, true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			server, x, cfg := startFakeClient(t, nil)
			if mode.stream {
				_ = x.Close()
				cfg.UpdateBuffer = 32
				var err error
				x, err = Dial(context.Background(), cfg)
				if err != nil {
					t.Fatal(err)
				}
				defer x.Close()
			}
			if mode.initialized {
				if _, err := x.InvokeObject(context.Background(), "help.getNearestDc", nil); err != nil {
					t.Fatal(err)
				}
			}
			entered, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			server.SetHandler(func(request tl.Dynamic) ([]byte, error) {
				blocked := "help.getConfig"
				if mode.initialized {
					blocked = "help.getNearestDc"
				}
				if request.Name == blocked {
					once.Do(func() { close(entered) })
					<-release
				}
				return bootstrap.FakeDefaultResult(request.Name)
			})
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			first := make(chan error, 1)
			go func() { _, err := x.InvokeObject(ctx, "help.getNearestDc", nil); first <- err }()
			defer func() { close(release); cancel(); <-first }()
			select {
			case <-entered:
			case <-ctx.Done():
				t.Fatal("first RPC did not reach peer")
			}
			calls := []func(context.Context) error{
				func(c context.Context) error { _, err := x.InvokeObject(c, "help.getNearestDc", nil); return err },
				func(c context.Context) error { _, err := x.Invoke(c, "help.getNearestDc", nil); return err },
				func(c context.Context) error { _, err := x.InvokeAny(c, "help.getNearestDc", nil); return err },
				func(c context.Context) error { return x.PingContext(c, 9) },
			}
			for i, call := range calls {
				short, stop := context.WithTimeout(ctx, 20*time.Millisecond)
				done := make(chan error, 1)
				go func() { done <- call(short) }()
				select {
				case err := <-done:
					stop()
					if !errors.Is(err, context.DeadlineExceeded) {
						t.Fatalf("call %d cancellation: %v", i, err)
					}
				case <-time.After(300 * time.Millisecond):
					stop()
					t.Fatalf("call %d ignored its deadline behind another RPC", i)
				}
			}
		})
	}
}

func TestConcurrentRPCReverseRepliesCancellationAndSchema(t *testing.T) {
	const count = 16
	key := make([]byte, 256)
	for i := range key {
		key[i] = byte(i + 1)
	}
	salt := [8]byte{5}
	arrived := make(chan int, count)
	releases := make([]chan struct{}, count)
	onces := make([]sync.Once, count)
	for i := range releases {
		releases[i] = make(chan struct{})
	}
	release := func(i int) { onces[i].Do(func() { close(releases[i]) }) }
	server, err := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: key, Salt: salt, ConcurrentHandlers: true, Handler: func(request tl.Dynamic) ([]byte, error) {
		if request.Name != "help.getAppConfig" {
			return bootstrap.FakeDefaultResult(request.Name)
		}
		i, ok := request.Fields["hash"].(int32)
		if !ok || i < 0 || i >= count {
			return nil, bootstrap.ErrFake
		}
		arrived <- int(i)
		<-releases[i]
		return schema.Builtin().Encode(tl.Dynamic{Name: "help.appConfig", Fields: map[string]any{"hash": i, "config": tl.Dynamic{Name: "jsonNull"}}})
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	defer func() {
		for i := range releases {
			release(i)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	x, err := Dial(ctx, Config{Endpoint: server.Addr(), Transport: Intermediate, AuthKey: key, ServerSalt: salt, APIID: 7, APIHash: []byte("synthetic-hash"), UpdateBuffer: 32})
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()
	if _, err := x.InvokeObject(ctx, "help.getNearestDc", nil); err != nil {
		t.Fatal(err)
	}
	type result struct {
		value *ObjectResult
		err   error
	}
	done := make([]chan result, count)
	var cancelOne context.CancelFunc
	for i := range done {
		done[i] = make(chan result, 1)
		callCtx := ctx
		if i == 5 {
			callCtx, cancelOne = context.WithCancel(ctx)
		}
		go func(i int, callCtx context.Context) {
			value, err := x.InvokeObject(callCtx, "help.getAppConfig", map[string]tlpack.Value{"hash": tlpack.VInt32(int32(i))})
			done[i] <- result{value, err}
		}(i, callCtx)
	}
	defer cancelOne()
	seen := make(map[int]bool)
	for range count {
		select {
		case i := <-arrived:
			seen[i] = true
		case <-ctx.Done():
			t.Fatal("RPCs were serialized or never reached the peer")
		}
	}
	if len(seen) != count {
		t.Fatal("concurrent requests were duplicated")
	}
	if err := server.Push(callbackUpdate()); err != nil {
		t.Fatal(err)
	}
	if update, err := x.NextUpdate(ctx); err != nil || update.Object() == nil {
		t.Fatal("update blocked behind RPCs", err)
	}
	refresh := make(chan error, 1)
	go func() { refresh <- x.SetSchema(x.ActiveSchema(), x.ActiveLayer()+1) }()
	cancelOne()
	select {
	case r := <-done[5]:
		if !errors.Is(r.err, context.Canceled) {
			t.Fatal("individual cancellation", r.err)
		}
	case <-ctx.Done():
		t.Fatal("individual cancellation blocked")
	}
	for i := count - 1; i >= 0; i-- {
		release(i)
		if i == 5 {
			continue
		}
		select {
		case r := <-done[i]:
			if r.err != nil {
				t.Fatal("reversed result failed", r.err)
			}
			v, _ := r.value.At("hash")
			if hash, _ := v.Int32(); hash != int32(i) {
				t.Fatal("response delivered to the wrong caller")
			}
		case <-ctx.Done():
			t.Fatal("reversed response was not correlated")
		}
	}
	select {
	case err := <-refresh:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("schema refresh did not finish")
	}
	if _, err := x.InvokeObject(ctx, "help.getNearestDc", nil); err != nil {
		t.Fatal("post-refresh initialization", err)
	}
}

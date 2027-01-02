package client

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

func TestManagedRPCPressureDoesNotDropAcceptedWork(t *testing.T) {
	const count = 128
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	entered := make(chan struct{}, count)
	release := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	key := bytes.Repeat([]byte{79}, 256)
	salt := [8]byte{8}
	server, err := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: key, Salt: salt, ConcurrentHandlers: true, Handler: func(q tl.Dynamic) ([]byte, error) {
		if q.Name != "help.getAppConfig" {
			return bootstrap.FakeDefaultResult(q.Name)
		}
		select {
		case entered <- struct{}{}:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		select {
		case <-release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		return schema.Builtin().Encode(tl.Dynamic{Name: "help.appConfig", Fields: map[string]any{"hash": q.Fields["hash"], "config": tl.Dynamic{Name: "jsonNull"}}})
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	defer unblock()
	var dials atomic.Int32
	cfg := Config{Endpoint: server.Addr(), Transport: Intermediate, AuthKey: key, ServerSalt: salt, APIID: 7, APIHash: []byte("synthetic"), UpdateBuffer: 32}
	m, err := NewManaged(cfg, func(ctx context.Context, c Config) (RPCSession, error) { dials.Add(1); return Dial(ctx, c) }, nil, RetryPolicy{MaxAttempts: 3})
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if _, e := m.InvokeObject(ctx, "help.getNearestDc", nil); e != nil {
		t.Fatal(e)
	}
	result := make(chan error, count)
	for i := range count {
		go func() {
			v, e := m.InvokeObject(ctx, "help.getAppConfig", map[string]tlpack.Value{"hash": tlpack.VInt32(int32(i))})
			if e == nil {
				raw, ok := v.Object().Field("hash")
				got, valid := raw.Int32()
				if !ok || !valid || got != int32(i) {
					e = ErrResultShape
				}
			}
			result <- e
		}()
	}
	for range count {
		select {
		case <-entered:
		case <-ctx.Done():
			t.Fatal("did not admit all pending requests")
		}
	}
	raw := m.live.Load().session.(*Client).session
	if e := raw.PingContext(ctx, 95); !errors.Is(e, ErrRPCBackpressure) {
		t.Fatalf("unadmitted raw RPC: %v", e)
	}
	short, stop := context.WithTimeout(ctx, 25*time.Millisecond)
	if _, e := m.InvokeObject(short, "help.getNearestDc", nil); !errors.Is(e, context.DeadlineExceeded) {
		stop()
		t.Fatalf("managed admission: %v", e)
	}
	stop()
	unblock()
	for range count {
		select {
		case e := <-result:
			if e != nil {
				t.Fatal("lost accepted call", e)
			}
		case <-ctx.Done():
			t.Fatal("waiters not recovered")
		}
	}
	if _, e := m.InvokeObject(ctx, "help.getNearestDc", nil); e != nil || dials.Load() != 1 {
		t.Fatalf("redials=%d subsequent=%v", dials.Load(), e)
	}
}

type pressuredRPCs struct {
	fakeSession
	pingErr error
}

func (s *pressuredRPCs) Ping(uint64) error { return s.pingErr }
func TestManagedAdmissionFailureDoesNotRedialOrReplay(t *testing.T) {
	var dials, calls int
	sess := &pressuredRPCs{pingErr: ErrRPCBackpressure}
	sess.call = func(context.Context, tl.Dynamic) (tl.Dynamic, error) {
		calls++
		if calls == 1 {
			return tl.Dynamic{}, ErrRPCBackpressure
		}
		return tl.Dynamic{Name: "ok"}, nil
	}
	m, e := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) { dials++; return sess, nil }, nil, RetryPolicy{MaxAttempts: 4})
	if e != nil {
		t.Fatal(e)
	}
	defer m.Close()
	_, e = m.Call(t.Context(), tl.Dynamic{Name: "test"})
	if !errors.Is(e, ErrRPCBackpressure) || calls != 1 {
		t.Fatal("retried refused call", e, calls)
	}
	if e = m.Ping(t.Context(), 4); !errors.Is(e, ErrRPCBackpressure) {
		t.Fatal(e)
	}
	v, e := m.Call(t.Context(), tl.Dynamic{Name: "test"})
	if e != nil || v.Name != "ok" || dials != 1 || sess.closed != 0 {
		t.Fatal(e, v, dials, sess.closed)
	}
}

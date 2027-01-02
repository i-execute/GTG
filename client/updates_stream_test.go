package client

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

func streamingClient(t testing.TB, capacity int) (*bootstrap.FakeServer, *Client) {
	t.Helper()
	server, old, cfg := startFakeClient(t, nil)
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	cfg.UpdateBuffer = capacity
	x, err := Dial(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = x.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err = x.InvokeObject(ctx, "help.getNearestDc", nil); err != nil {
		t.Fatal(err)
	}
	return server, x
}

func BenchmarkContinuousEncryptedCallback(b *testing.B) {
	server, x := streamingClient(b, 256)
	update := callbackUpdate()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	b.ReportAllocs()
	for b.Loop() {
		if err := server.Push(update); err != nil {
			b.Fatal(err)
		}
		received, err := x.NextUpdate(ctx)
		if err != nil {
			b.Fatal(err)
		}
		if received.Object() == nil || received.Object().Plan().Name != "updateBotCallbackQuery" {
			b.Fatal("callback not decoded")
		}
	}
}

func callbackUpdate() tl.Dynamic {
	return tl.Dynamic{Name: "updateBotCallbackQuery", Fields: map[string]any{
		"flags": int32(1), "query_id": int64(9007199254740993), "user_id": int64(42), "peer": tl.Dynamic{Name: "peerUser", Fields: map[string]any{"user_id": int64(42)}}, "msg_id": int32(7), "chat_instance": int64(11), "data": []byte("option"),
	}}
}

func TestContinuousUpdateWithoutRPCAndReentrantReply(t *testing.T) {
	server, x := streamingClient(t, 8)
	before := server.Requests.Load()
	if err := server.Push(callbackUpdate()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	update, err := x.NextUpdate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	v, ok := update.At("data")
	data, _ := v.Bytes()
	if !ok || string(data) != "option" {
		t.Fatal("pushed callback data lost")
	}
	v, _ = update.At("query_id")
	id, _ := v.Int64()
	if id != 9007199254740993 {
		t.Fatal("query id lost precision")
	}
	if server.Requests.Load() != before {
		t.Fatal("receiving update invoked an RPC")
	}
	// This is the same operation a handler performs; the receive goroutine must
	// not own the RPC mutex while delivering the event.
	if _, err = x.InvokeObject(ctx, "help.getNearestDc", map[string]tlpack.Value{}); err != nil {
		t.Fatal(err)
	}
	if string(data) != "option" {
		t.Fatal("retained event was cleared by next RPC")
	}
	if err = x.PingContext(ctx, 77); err != nil {
		t.Fatal(err)
	}
}

func TestContinuousStreamServiceRecovery(t *testing.T) {
	for _, kind := range []string{"salt", "badmsg", "gzip", "container", "duplicate"} {
		t.Run(kind, func(t *testing.T) {
			server, x := streamingClient(t, 8)
			switch kind {
			case "salt":
				server.SetSalt([8]byte{9})
				server.BadSaltOnce.Store(true)
			case "badmsg":
				server.BadMsgOnce.Store(true)
			case "gzip":
				server.GzipOnce.Store(true)
			case "container":
				server.ContainerOnce.Store(true)
				server.NewSessionOnce.Store(true)
			case "duplicate":
				server.DupOnce.Store(true)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if _, err := x.InvokeObject(ctx, "help.getNearestDc", nil); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestContinuousStreamOverflowIsExplicit(t *testing.T) {
	server, x := streamingClient(t, 1)
	for i := 0; i < 4; i++ {
		if err := server.Push(callbackUpdate()); err != nil {
			break
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	select {
	case <-x.stream.Done():
	case <-ctx.Done():
		t.Fatal("queue did not overflow")
	}
	for i := 0; i < 6; i++ {
		_, err := x.NextUpdate(ctx)
		if errors.Is(err, ErrUpdatesOverflow) {
			return
		}
		if err != nil {
			t.Fatalf("expected overflow, got %v", err)
		}
	}
	t.Fatal("overflow was silently ignored")
}

func TestContinuousNextUpdateCancellation(t *testing.T) {
	_, x := streamingClient(t, 8)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := x.NextUpdate(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := x.InvokeObject(context.Background(), "help.getNearestDc", nil); err != nil {
		t.Fatal("update waiter cancelled connection", err)
	}
}

func TestContinuousManagedHandlerCanReply(t *testing.T) {
	server, old, cfg := startFakeClient(t, nil)
	server.SetHandler(func(req tl.Dynamic) ([]byte, error) {
		if req.Name == "messages.setBotCallbackAnswer" {
			if req.Fields["query_id"] != int64(9007199254740993) {
				t.Error("callback identity changed")
			}
			return schema.Builtin().Encode(tl.Dynamic{Name: "boolTrue"})
		}
		return bootstrap.FakeDefaultResult(req.Name)
	})
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	cfg.UpdateBuffer = 8
	x, err := DialManaged(cfg, nil, RetryPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err = x.InvokeObject(ctx, "help.getNearestDc", nil); err != nil {
		t.Fatal(err)
	}
	if err = server.Push(callbackUpdate()); err != nil {
		t.Fatal(err)
	}
	stop := errors.New("handler completed")
	err = x.RunUpdates(ctx, func(ctx context.Context, update *ObjectResult) error {
		if update.Object().Plan().Name != "updateBotCallbackQuery" {
			t.Fatal("wrong update")
		}
		queryID, _ := update.At("query_id")
		if _, err := x.InvokeObject(ctx, "messages.setBotCallbackAnswer", map[string]tlpack.Value{"query_id": queryID, "cache_time": tlpack.VInt32(0)}); err != nil {
			return err
		}
		return stop
	})
	if !errors.Is(err, stop) {
		t.Fatal(err)
	}
}

func TestContinuousUnknownUpdateRemainsLossless(t *testing.T) {
	server, x := streamingClient(t, 8)
	declarations := append(schema.Builtin().Declarations(), tl.Declaration{Name: "testFutureUpdate", Constructor: 0x11223340, Result: "Update", Fields: []tl.Field{{Name: "value", Type: "long", Flag: -1}}})
	schema, err := tl.Build(declarations)
	if err != nil {
		t.Fatal(err)
	}
	server.SetSchema(schema)
	if err = server.Push(tl.Dynamic{Name: "testFutureUpdate", Fields: map[string]any{"value": int64(9007199254740993)}}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	update, err := x.NextUpdate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	unknown := update.Unknown()
	if unknown == nil || unknown.ID != 0x11223340 || len(unknown.Raw) != 12 {
		t.Fatal("unknown update was lost")
	}
	registry, err := tlpack.Compile(schema.Declarations())
	if err != nil {
		t.Fatal(err)
	}
	decoded, unrecognized, err := tlpack.DecodeWith(registry, unknown.Raw, tlpack.DefaultLimits())
	if err != nil || unrecognized != nil || decoded.Plan().Name != "testFutureUpdate" {
		t.Fatal("unknown raw cannot be decoded after schema adoption", err)
	}
	if err = server.Push(tl.Dynamic{Name: "updateShort", Fields: map[string]any{"update": tl.Dynamic{Name: "testFutureUpdate", Fields: map[string]any{"value": int64(7)}}, "date": int32(1)}}); err != nil {
		t.Fatal(err)
	}
	nested, err := x.NextUpdate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !errors.Is(nested.DecodeError(), tlpack.ErrUnknownConstructor) || len(nested.Raw()) == 0 {
		t.Fatal("unknown nested event was discarded")
	}
	decoded, unrecognized, err = tlpack.DecodeWith(registry, nested.Raw(), tlpack.DefaultLimits())
	if err != nil || unrecognized != nil || decoded.Plan().Name != "updateShort" {
		t.Fatal("nested event could not be decoded after refresh", err)
	}
}

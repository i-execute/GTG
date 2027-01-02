package client

import (
	"context"
	"crypto/rand"
	"errors"
	"github.com/i-execute/GTG/internal/testschema"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/goleak"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/views"
)

func TestObjectResultStringsSurviveBufferClear(t *testing.T) {
	server, conn, _ := startFakeClient(t, func(req tl.Dynamic) ([]byte, error) {
		if req.Name == "contacts.resolveUsername" {
			user, err := bootstrap.FakeDynamic("user", map[string]any{
				"id":         int64(777),
				"first_name": "Alice",
				"username":   "alice_test",
			})
			if err != nil {
				return nil, err
			}
			peer, err := bootstrap.FakeDynamic("peerUser", map[string]any{"user_id": int64(777)})
			if err != nil {
				return nil, err
			}
			resolved, err := bootstrap.FakeDynamic("contacts.resolvedPeer", map[string]any{
				"peer":  peer,
				"chats": []any{},
				"users": []any{user},
			})
			if err != nil {
				return nil, err
			}
			return schema.Builtin().Encode(resolved)
		}
		return bootstrap.FakeDefaultResult(req.Name)
	})
	_ = server

	res, err := conn.InvokeAny(context.Background(), "contacts.resolveUsername", Params{"username": "alice_test"})
	if err != nil {
		t.Fatalf("InvokeAny: %v", err)
	}
	v, ok := res.At("users.0.username")
	if !ok {
		t.Fatal("missing users.0.username")
	}
	got, _ := v.String()
	if got != "alice_test" {
		t.Fatalf("username corrupted/zeroed: %q", got)
	}
	fnV, _ := res.At("users.0.first_name")
	fn, _ := fnV.String()
	if fn != "Alice" {
		t.Fatalf("first_name corrupted/zeroed: %q", fn)
	}
}

func TestInvokeObjectRPCErrorOnVectorMethod(t *testing.T) {
	_, conn, _ := startFakeClient(t, func(req tl.Dynamic) ([]byte, error) {
		if req.Name == "users.getUsers" {
			return schema.Builtin().Encode(tl.Dynamic{
				Name: "rpc_error",
				Fields: map[string]any{
					"error_code":    int32(401),
					"error_message": "AUTH_KEY_UNREGISTERED",
				},
			})
		}
		return bootstrap.FakeDefaultResult(req.Name)
	})
	_, err := conn.GetMeUser(context.Background())
	if err == nil {
		t.Fatal("expected RPC error")
	}
	var rpcErr *RPCError
	if !errors.As(err, &rpcErr) || rpcErr.Code != 401 || rpcErr.Message != "AUTH_KEY_UNREGISTERED" {
		t.Fatalf("unexpected error: %v", err)
	}
	if !IsSessionInvalid(err) {
		t.Fatal("AUTH_KEY_UNREGISTERED must be classified as invalid session")
	}
}

func TestManagedAutoSchemaSyncAndTomorrowInvoke(t *testing.T) {
	next := testschema.Next(t, "../schema")
	httpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api.tl":
			_, _ = w.Write(next.API)
		case "/mtproto.tl":
			_, _ = w.Write(next.MTProto)
		default:
			http.NotFound(w, r)
		}
	}))
	defer httpSrv.Close()

	store, err := schema.NewDesktop(schema.DesktopOptions{
		Dir:           t.TempDir(),
		PrimaryBase:   httpSrv.URL,
		MirrorBase:    httpSrv.URL,
		ResolveCommit: func(context.Context, string) string { return "deadbeef" },
	})
	if err != nil {
		t.Fatal(err)
	}

	futureSchema, _ := tomorrowSchemas(t)
	server, err := bootstrap.StartFake(bootstrap.FakeConfig{Handshake: true})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	server.SetSchema(futureSchema)
	server.SetHandler(func(req tl.Dynamic) ([]byte, error) {
		if req.Name == "messages.sendFuture" {
			return futureSchema.Encode(tl.Dynamic{Name: "futureConfig", Fields: map[string]any{"expires": int32(9876)}})
		}
		return bootstrap.FakeDefaultResult(req.Name)
	})

	pub, _ := server.PublicKey()
	authRes, err := bootstrap.CreateAuthKeyWithKeys(context.Background(), server.Addr(), bootstrap.Intermediate, false, 1, []core.RSAPublicKey{pub}, rand.Reader)
	if err != nil {
		t.Fatalf("handshake: %v", err)
	}
	defer authRes.Close()

	cfg := configFromAuth(authRes)
	cfg.Schema = &schema.ResolveOptions{
		Mode:     schema.ModeTrack,
		Store:    store,
		Validate: schema.ValidateOptions{SkipTDLib: true},
	}

	managed, err := DialManaged(cfg, nil, RetryPolicy{MaxAttempts: 2, Backoff: 10 * time.Millisecond})
	if err != nil {
		t.Fatalf("DialManaged: %v", err)
	}
	defer managed.Close()

	if err := managed.Connect(context.Background()); err != nil {
		t.Fatalf("Connect with auto-schema: %v", err)
	}
	if managed.ActiveLayer() != next.Meta.Layer {
		t.Fatalf("ActiveLayer() = %d, want %d", managed.ActiveLayer(), next.Meta.Layer)
	}

	res, err := managed.InvokeAny(context.Background(), "messages.sendFuture", Params{
		"peer":    map[string]any{"_": "inputPeerSelf"},
		"message": "dynamic-live",
	})
	if err != nil {
		t.Fatalf("InvokeAny messages.sendFuture: %v", err)
	}
	expV, ok := res.At("expires")
	if !ok {
		t.Fatal("missing expires")
	}
	if exp, _ := expV.Int32(); exp != 9876 {
		t.Fatalf("expires = %d, want 9876", exp)
	}
}

func TestManagedLifecycleReconnectAndPush(t *testing.T) {
	defer goleak.VerifyNone(t)

	server, managed := startFakeManaged(t, nil, nil)
	var pushes atomic.Int32
	managed.OnUpdate(func(obj *tlpack.Object) {
		if u, ok := views.UpdateOf(obj); ok && u.Kind() == "updateNewMessage" {
			pushes.Add(1)
		}
	})

	server.SetHandler(func(req tl.Dynamic) ([]byte, error) {
		if req.Name == "help.getConfig" {
			upd, err := bootstrap.FakeUpdateNewMessage(55, 9, "piggyback")
			if err == nil {
				_ = server.Push(upd)
			}
		}
		return bootstrap.FakeDefaultResult(req.Name)
	})

	var connects, disconnects atomic.Int32
	lifeCtx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- managed.RunLifecycle(lifeCtx, LifecycleOptions{
			PingInterval:   120 * time.Millisecond,
			InitialBackoff: 20 * time.Millisecond,
			MaxBackoff:     100 * time.Millisecond,
			OnConnect:      func() { connects.Add(1) },
			OnDisconnect:   func(error) { disconnects.Add(1) },
		})
	}()

	// Wait for initial connect.
	deadline := time.Now().Add(3 * time.Second)
	for connects.Load() < 1 && time.Now().Before(deadline) {
		time.Sleep(15 * time.Millisecond)
	}
	if connects.Load() < 1 {
		cancel()
		<-done
		t.Fatal("lifecycle never connected")
	}

	// Trigger RPC so server piggybacks a push update.
	if _, err := managed.GetConfig(context.Background()); err != nil {
		cancel()
		<-done
		t.Fatalf("GetConfig: %v", err)
	}

	// Force disconnect and wait for lifecycle to auto-reconnect.
	server.DropClients()
	deadline = time.Now().Add(3 * time.Second)
	for connects.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if connects.Load() < 2 || disconnects.Load() < 1 {
		cancel()
		<-done
		t.Fatalf("expected reconnect: connects=%d disconnects=%d", connects.Load(), disconnects.Load())
	}

	cancel()
	select {
	case err := <-done:
		if err != nil && !errors.Is(err, context.Canceled) {
			t.Fatalf("RunLifecycle exit: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("RunLifecycle did not exit on cancel")
	}
	_ = managed.Close()
	_ = server.Close()
}

func TestManagedAcceptsWebSocketTarget(t *testing.T) {
	key := make([]byte, 256)
	m, err := NewManaged(Config{
		AuthKey: key,
		WS:      &WSConfig{DC: 2},
	}, func(context.Context, Config) (RPCSession, error) {
		return nil, errors.New("not dialed")
	}, nil, RetryPolicy{MaxAttempts: 1})
	if err != nil || m == nil {
		t.Fatalf("NewManaged WS target rejected: %v", err)
	}
	_ = m.Close()
}

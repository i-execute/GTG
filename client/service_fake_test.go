package client

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func startFakeClient(t testing.TB, handler bootstrap.FakeHandler) (*bootstrap.FakeServer, *Client, Config) {
	t.Helper()
	key := make([]byte, 256)
	for index := range key {
		key[index] = byte(index + 1)
	}
	var salt [8]byte
	salt[0] = 5
	server, err := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: key, Salt: salt, Handler: handler})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Close() })
	config := Config{
		Endpoint:      server.Addr(),
		Transport:     Intermediate,
		AuthKey:       key,
		ServerSalt:    salt,
		APIID:         7,
		APIHash:       []byte("api-hash"),
		DeviceModel:   "test",
		SystemVersion: "test",
		AppVersion:    "test",
		Language:      "en",
	}
	connection, err := Dial(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	return server, connection, config
}

func startFakeManaged(t *testing.T, handler bootstrap.FakeHandler, resolver DCResolver) (*bootstrap.FakeServer, *Managed) {
	t.Helper()
	key := make([]byte, 256)
	for index := range key {
		key[index] = byte(index + 1)
	}
	var salt [8]byte
	salt[0] = 5
	server, err := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: key, Salt: salt, Handler: handler})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Close() })
	config := Config{
		Endpoint:      server.Addr(),
		Transport:     Intermediate,
		AuthKey:       key,
		ServerSalt:    salt,
		APIID:         7,
		APIHash:       []byte("api-hash"),
		DeviceModel:   "test",
		SystemVersion: "test",
		AppVersion:    "test",
		Language:      "en",
	}
	managed, err := NewManaged(config, func(ctx context.Context, value Config) (RPCSession, error) {
		return Dial(ctx, value)
	}, resolver, RetryPolicy{MaxAttempts: 3, Backoff: 20 * time.Millisecond, MaxFloodWait: 3 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = managed.Close() })
	return server, managed
}

func TestA3ServiceFrames(t *testing.T) {
	t.Run("pong", func(t *testing.T) {
		_, connection, _ := startFakeClient(t, nil)
		if err := connection.Ping(77); err != nil {
			t.Fatalf("ping: %v", err)
		}
	})

	t.Run("bad_server_salt", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		server, connection, _ := startFakeClient(t, nil)
		var next [8]byte
		next[0] = 9
		server.SetSalt(next)
		server.BadSaltOnce.Store(true)
		if _, err := connection.Call(ctx, tl.Dynamic{Name: "help.getConfig", Fields: map[string]any{}}); err != nil {
			t.Fatalf("call: %v", err)
		}
		salt, _, ok := connection.SessionState()
		if !ok || salt != next {
			t.Fatalf("salt not updated: %v", salt)
		}
	})

	t.Run("bad_msg_notification", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		server, connection, _ := startFakeClient(t, nil)
		server.BadMsgOnce.Store(true)
		if _, err := connection.Call(ctx, tl.Dynamic{Name: "help.getConfig", Fields: map[string]any{}}); err != nil {
			t.Fatalf("call: %v", err)
		}
	})

	t.Run("gzip_packed", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		server, connection, _ := startFakeClient(t, nil)
		server.GzipOnce.Store(true)
		value, err := connection.Call(ctx, tl.Dynamic{Name: "help.getConfig", Fields: map[string]any{}})
		if err != nil {
			t.Fatalf("call: %v", err)
		}
		if value.Name != "config" {
			t.Fatalf("name = %q", value.Name)
		}
	})

	t.Run("container_new_session", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		server, connection, _ := startFakeClient(t, nil)
		var next [8]byte
		next[0] = 11
		server.SetSalt(next)
		server.ContainerOnce.Store(true)
		server.NewSessionOnce.Store(true)
		if _, err := connection.Call(ctx, tl.Dynamic{Name: "help.getConfig", Fields: map[string]any{}}); err != nil {
			t.Fatalf("call: %v", err)
		}
		salt, _, ok := connection.SessionState()
		if !ok || salt != next {
			t.Fatalf("salt not updated: %v", salt)
		}
	})

	t.Run("duplicate_and_reordered", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		server, connection, _ := startFakeClient(t, nil)
		server.DupOnce.Store(true)
		if _, err := connection.Call(ctx, tl.Dynamic{Name: "help.getConfig", Fields: map[string]any{}}); err != nil {
			t.Fatalf("call: %v", err)
		}
	})

	t.Run("msgs_ack", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		server, connection, _ := startFakeClient(t, nil)
		server.SetHandler(func(request tl.Dynamic) ([]byte, error) {
			if request.Name == "help.getConfig" {
				update, err := bootstrap.FakeUpdateNewMessage(1, 9, "push")
				if err != nil {
					return nil, err
				}
				if err := server.Push(update); err != nil {
					return nil, err
				}
			}
			return bootstrap.FakeDefaultResult(request.Name)
		})
		if _, err := connection.Call(ctx, tl.Dynamic{Name: "help.getConfig", Fields: map[string]any{}}); err != nil {
			t.Fatalf("call: %v", err)
		}
		if server.Acks.Load() < 1 {
			t.Fatalf("acks = %d", server.Acks.Load())
		}
	})

	t.Run("flood_wait_limited", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		server, managed := startFakeManaged(t, nil, nil)
		server.FloodOnce.Store(true)
		start := time.Now()
		if _, err := managed.Call(ctx, tl.Dynamic{Name: "help.getConfig", Fields: map[string]any{}}); err != nil {
			t.Fatalf("call: %v", err)
		}
		if elapsed := time.Since(start); elapsed < time.Second || elapsed > 5*time.Second {
			t.Fatalf("elapsed = %v", elapsed)
		}
	})

	t.Run("disconnect_reconnect", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		server, managed := startFakeManaged(t, nil, nil)
		if _, err := managed.Call(ctx, tl.Dynamic{Name: "help.getConfig", Fields: map[string]any{}}); err != nil {
			t.Fatalf("first call: %v", err)
		}
		server.DropClients()
		if _, err := managed.Call(ctx, tl.Dynamic{Name: "help.getConfig", Fields: map[string]any{}}); err != nil {
			t.Fatalf("second call: %v", err)
		}
	})

	t.Run("dc_migration", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		key := make([]byte, 256)
		for index := range key {
			key[index] = byte(index + 1)
		}
		var salt [8]byte
		salt[0] = 5
		migratePayload, err := schema.Builtin().Encode(tl.Dynamic{Name: "rpc_error", Fields: map[string]any{
			"error_code":    int32(303),
			"error_message": "BOT_MIGRATE_2",
		}})
		if err != nil {
			t.Fatal(err)
		}
		first, err := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: key, Salt: salt, Handler: func(request tl.Dynamic) ([]byte, error) {
			if request.Name == "auth.importBotAuthorization" {
				return append([]byte(nil), migratePayload...), nil
			}
			return bootstrap.FakeDefaultResult(request.Name)
		}})
		if err != nil {
			t.Fatal(err)
		}
		defer first.Close()
		otherKey := append([]byte(nil), key...)
		otherKey[0] ^= 0x70
		second, err := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: otherKey, Salt: salt})
		if err != nil {
			t.Fatal(err)
		}
		defer second.Close()
		config := Config{
			Endpoint:      first.Addr(),
			Transport:     Intermediate,
			AuthKey:       key,
			ServerSalt:    salt,
			APIID:         7,
			APIHash:       []byte("api-hash"),
			DeviceModel:   "test",
			SystemVersion: "test",
			AppVersion:    "test",
			Language:      "en",
		}
		managed, err := NewManaged(config, func(ctx context.Context, value Config) (RPCSession, error) {
			return Dial(ctx, value)
		}, func(ctx context.Context, value Config, dc int) (Config, error) {
			if dc != 2 {
				t.Fatalf("migrate dc = %d", dc)
			}
			value.Endpoint = second.Addr()
			value.AuthKey = otherKey
			return value, nil
		}, RetryPolicy{MaxAttempts: 3, Backoff: 10 * time.Millisecond, MaxFloodWait: time.Second})
		if err != nil {
			t.Fatal(err)
		}
		defer managed.Close()
		request := tl.Dynamic{Name: "auth.importBotAuthorization", Fields: map[string]any{
			"flags":          int32(0),
			"api_id":         int32(7),
			"api_hash":       "api-hash",
			"bot_auth_token": "token",
		}}
		if _, err := managed.Call(ctx, request); err != nil {
			t.Fatalf("migrate call: %v", err)
		}
		if second.Requests.Load() < 1 {
			t.Fatalf("second server requests = %d", second.Requests.Load())
		}
	})

	t.Run("context_cancel", func(t *testing.T) {
		_, managed := startFakeManaged(t, nil, nil)
		cancelled, cancelNow := context.WithCancel(context.Background())
		cancelNow()
		start := time.Now()
		_, err := managed.Call(cancelled, tl.Dynamic{Name: "help.getConfig", Fields: map[string]any{}})
		if err == nil {
			t.Fatal("cancelled call succeeded")
		}
		if elapsed := time.Since(start); elapsed > 3*time.Second {
			t.Fatalf("elapsed = %v", elapsed)
		}
	})

	t.Run("keepalive", func(t *testing.T) {
		_, managed := startFakeManaged(t, nil, nil)
		keepCtx, stopKeep := context.WithTimeout(context.Background(), 1200*time.Millisecond)
		defer stopKeep()
		done := make(chan error, 1)
		go func() {
			done <- managed.KeepAlive(keepCtx, 300*time.Millisecond)
		}()
		select {
		case err := <-done:
			if err != nil && !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("keepalive: %v", err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("keepalive hung")
		}
	})
}

package client

import (
	"context"
	"crypto/rand"
	"errors"
	"net"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/runtime"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/session"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/updates"
	"go.uber.org/goleak"
)

func fakeDifferencePayload(t *testing.T, full bool) []byte {
	t.Helper()
	if !full {
		payload, err := bootstrap.FakeDynamic("updates.differenceEmpty", map[string]any{
			"date": int32(100),
			"seq":  int32(0),
		})
		if err != nil {
			t.Fatal(err)
		}
		data, err := schema.Builtin().Encode(payload)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	update, err := bootstrap.FakeUpdateNewMessage(1, 9, "echo")
	if err != nil {
		t.Fatal(err)
	}
	state, err := bootstrap.FakeDynamic("updates.state", map[string]any{
		"pts":          int32(6),
		"qts":          int32(0),
		"date":         int32(100),
		"seq":          int32(0),
		"unread_count": int32(0),
	})
	if err != nil {
		t.Fatal(err)
	}
	difference, err := bootstrap.FakeDynamic("updates.difference", map[string]any{
		"other_updates": []any{update},
		"state":         state,
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := schema.Builtin().Encode(difference)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func pollingInitialPayload(t *testing.T) []byte {
	t.Helper()
	state, err := bootstrap.FakeDynamic("updates.state", map[string]any{"pts": int32(1), "qts": int32(0), "date": int32(1), "seq": int32(0), "unread_count": int32(0)})
	if err != nil {
		t.Fatal(err)
	}
	data, err := schema.Builtin().Encode(state)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestA2EndToEndFake(t *testing.T) {
	key := make([]byte, 256)
	for index := range key {
		key[index] = byte(index + 1)
	}
	var salt [8]byte
	salt[0] = 5
	server, err := bootstrap.StartFake(bootstrap.FakeConfig{Handshake: true, AuthKey: key, Salt: salt})
	if err != nil {
		t.Fatal(err)
	}
	server.SetHandler(func(request tl.Dynamic) ([]byte, error) {
		if request.Name == "updates.getState" {
			return pollingInitialPayload(t), nil
		}
		if request.Name == "updates.getDifference" {
			pts := int(0)
			switch value := request.Fields["pts"].(type) {
			case int:
				pts = value
			case int32:
				pts = int(value)
			case int64:
				pts = int(value)
			}
			if pts < 5 {
				return fakeDifferencePayload(t, true), nil
			}
			return fakeDifferencePayload(t, false), nil
		}
		return bootstrap.FakeDefaultResult(request.Name)
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	runCtx, cancelRun := context.WithCancel(context.Background())
	var runDone chan error
	var managed *Managed
	defer func() {
		cancelRun()
		if managed != nil {
			_ = managed.Close()
		}
		_ = server.Close()
		goleak.VerifyNone(t)
	}()

	public, _ := server.PublicKey()
	authResult, err := bootstrap.CreateAuthKeyWithKeys(ctx, server.Addr(), bootstrap.Intermediate, false, 1, []core.RSAPublicKey{public}, rand.Reader)
	if err != nil {
		t.Fatalf("handshake: %v", err)
	}
	defer authResult.Close()
	baseline := bootstrap.HandshakeCount()

	policy := RetryPolicy{MaxAttempts: 3, Backoff: 20 * time.Millisecond, MaxFloodWait: 3 * time.Second}
	managedConfig := configFromAuth(authResult)
	managed, err = NewManaged(managedConfig, func(ctx context.Context, value Config) (RPCSession, error) {
		return Dial(ctx, value)
	}, nil, policy)
	if err != nil {
		t.Fatalf("managed: %v", err)
	}

	authorize := tl.Dynamic{Name: "auth.importBotAuthorization", Fields: map[string]any{
		"flags":          int32(0),
		"api_id":         int32(7),
		"api_hash":       "api-hash",
		"bot_auth_token": "token",
	}}
	value, err := managed.Call(ctx, authorize)
	if err != nil || value.Name != "auth.authorization" {
		t.Fatalf("authorize: %v %v", err, value.Name)
	}

	value, err = managed.Call(ctx, tl.Dynamic{Name: "help.getConfig", Fields: map[string]any{}})
	if err != nil || value.Name != "config" {
		t.Fatalf("config: %v %v", err, value.Name)
	}

	selfUser := tl.Dynamic{Name: "inputUserSelf", Fields: map[string]any{}}
	value, err = managed.Call(ctx, tl.Dynamic{Name: "users.getUsers", Fields: map[string]any{"id": []any{selfUser}}})
	if err != nil || value.Name != "Vector<User>" {
		t.Fatalf("users: %v %v", err, value.Name)
	}
	if items, ok := value.Fields["items"].([]any); !ok || len(items) != 1 {
		t.Fatalf("users items rejected")
	} else if user, ok := items[0].(tl.Dynamic); !ok || user.Fields["id"] != int64(42) {
		t.Fatalf("user id rejected: %v", items[0])
	}

	peer, err := bootstrap.FakeDynamic("inputPeerUser", map[string]any{"user_id": int64(9), "access_hash": int64(10)})
	if err != nil {
		t.Fatal(err)
	}
	entitiesCache := entities.New()
	entitiesCache.Put(entities.Entity{ID: 9, AccessHash: 10, Kind: entities.User})
	state, err := updates.New(updates.Snapshot{})
	if err != nil {
		t.Fatal(err)
	}
	adapter, err := runtime.NewMTProtoAdapter(managed, state, entitiesCache, 100*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	router := runtime.NewRouter()
	var gotMu sync.Mutex
	var got runtime.Update
	if _, err := router.Handle(0, 0, func(handlerCtx context.Context, update runtime.Update) error {
		gotMu.Lock()
		got = update
		gotMu.Unlock()
		cancelRun()
		return nil
	}, runtime.Type(runtime.KindMessage)); err != nil {
		t.Fatalf("router: %v", err)
	}
	bot, err := runtime.NewClient(runtime.WithTransport(runtime.TransportMTProto), runtime.WithMTProto(adapter), runtime.WithRouter(router))
	if err != nil {
		t.Fatalf("bot: %v", err)
	}
	runDone = make(chan error, 1)
	go func() {
		runDone <- bot.Run(runCtx)
	}()

	deadline := time.Now().Add(5 * time.Second)
	for {
		gotMu.Lock()
		update := got
		gotMu.Unlock()
		if update.Message != nil && update.Message.Chat.ID == 9 {
			if string(update.Message.Text) != "echo" {
				t.Fatalf("update message rejected: %q", update.Message.Text)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("updateNewMessage not delivered")
		}
		time.Sleep(10 * time.Millisecond)
	}

	if _, err := managed.Call(ctx, tl.Dynamic{Name: "messages.sendMessage", Fields: map[string]any{
		"peer":      peer,
		"message":   "hello",
		"random_id": int64(12345),
	}}); err != nil {
		t.Fatalf("send: %v", err)
	}
	if _, err := managed.Call(ctx, tl.Dynamic{Name: "messages.editMessage", Fields: map[string]any{
		"peer":    peer,
		"id":      int32(1),
		"message": "edited",
	}}); err != nil {
		t.Fatalf("edit: %v", err)
	}
	if _, err := managed.Call(ctx, tl.Dynamic{Name: "messages.deleteMessages", Fields: map[string]any{
		"revoke": true,
		"id":     []any{int32(1)},
	}}); err != nil {
		t.Fatalf("delete: %v", err)
	}

	server.DropClients()
	if _, err := managed.Call(ctx, tl.Dynamic{Name: "help.getConfig", Fields: map[string]any{}}); err != nil {
		t.Fatalf("reconnect call: %v", err)
	}

	select {
	case runErr := <-runDone:
		if runErr != nil && !errors.Is(runErr, context.Canceled) {
			t.Fatalf("run: %v", runErr)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("run did not stop")
	}

	folder := t.TempDir()
	credential, err := session.NewRawCredential(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	host, portRaw, err := net.SplitHostPort(server.Addr())
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portRaw)
	if err != nil {
		t.Fatal(err)
	}
	dc := session.DC{ID: 1, Address: host, Port: uint16(port)}
	account := session.Account{
		Kind:       session.BotAccount,
		DCID:       1,
		DCs:        []session.DC{dc},
		AuthKey:    append([]byte(nil), managedConfig.AuthKey...),
		ServerSalt: managedConfig.ServerSalt,
		UserID:     42,
		APIID:      7,
		BotToken:   []byte("token"),
		Layer:      int32(schema.BuiltinLayer()),
	}
	store := session.NewStore()
	if err := store.Put("bot", account); err != nil {
		t.Fatalf("store put: %v", err)
	}
	vaultPath := filepath.Join(folder, "vault.dat")
	if err := session.SaveFile(vaultPath, store, credential); err != nil {
		t.Fatalf("save: %v", err)
	}
	restoredStore, err := session.LoadFile(vaultPath, credential)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	restored, err := restoredStore.Get("bot")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	restoredConfig, err := ConfigFromAccount(restored, 7, []byte("api-hash"))
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	connection, err := Dial(context.Background(), restoredConfig)
	if err != nil {
		t.Fatalf("restore dial: %v", err)
	}
	value, err = connection.Call(context.Background(), tl.Dynamic{Name: "users.getUsers", Fields: map[string]any{"id": []any{selfUser}}})
	if err != nil {
		t.Fatalf("restore call: %v", err)
	}
	if value.Name != "Vector<User>" {
		t.Fatalf("restore result: %q", value.Name)
	}
	_ = connection.Close()
	if count := bootstrap.HandshakeCount(); count != baseline {
		t.Fatalf("handshake count = %d, want %d", count, baseline)
	}
}

func configFromAuth(result bootstrap.AuthResult) Config {
	return Config{
		Endpoint:      result.Endpoint,
		Transport:     Intermediate,
		AuthKey:       result.AuthKey,
		ServerSalt:    result.ServerSalt,
		TimeOffset:    result.TimeOffset,
		APIID:         7,
		APIHash:       []byte("api-hash"),
		DeviceModel:   "test",
		SystemVersion: "test",
		AppVersion:    "test",
		Language:      "en",
	}
}

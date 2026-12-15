package secret_test

import (
	"context"
	"crypto/rand"
	"sync"
	"testing"
	"time"

	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/secret"
	"github.com/i-execute/GTG/tl"
)

type selfInvoker struct {
	handler func(tl.Dynamic) ([]byte, error)
	fromB   bool
}

func (s *selfInvoker) Call(ctx context.Context, request tl.Dynamic) (tl.Dynamic, error) {
	if s.fromB && (request.Name == "messages.sendEncrypted" || request.Name == "messages.sendEncryptedService") {
		data, _ := request.Fields["data"].([]byte)
		s.handler(tl.Dynamic{Name: "capture", Fields: map[string]any{"data": data}})
		return tl.Dynamic{Name: "messages.sentEncryptedMessage", Fields: map[string]any{"date": int32(2)}}, nil
	}
	payload, err := s.handler(request)
	if err != nil {
		return tl.Dynamic{}, err
	}
	decoded, _, err := schema.Builtin().Decode(payload)
	return decoded, err
}

func TestSecretChatOverWireFake(t *testing.T) {
	key := make([]byte, 256)
	for index := range key {
		key[index] = byte(index + 7)
	}
	var salt [8]byte
	salt[0] = 9
	server, err := bootstrap.StartFake(bootstrap.FakeConfig{Handshake: true, AuthKey: key, Salt: salt})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()

	state := struct {
		gA     []byte
		gB     []byte
		chatB  *secret.Chat
		inboxA [][]byte
	}{}
	var stateMu sync.Mutex

	handler := func(request tl.Dynamic) ([]byte, error) {
		switch request.Name {
		case "messages.getDhConfig":
			group := core.KnownDHGroup()
			random := make([]byte, 256)
			if _, err := rand.Read(random); err != nil {
				return nil, err
			}
			return schema.Builtin().Encode(tl.Dynamic{
				Name: "messages.dhConfig",
				Fields: map[string]any{
					"g":       int32(group.G.Int64()),
					"p":       group.P.Bytes(),
					"version": int32(1),
					"random":  random,
				},
			})
		case "messages.requestEncryption":
			stateMu.Lock()
			state.gA, _ = request.Fields["g_a"].([]byte)
			stateMu.Unlock()
			return schema.Builtin().Encode(tl.Dynamic{
				Name: "encryptedChatWaiting",
				Fields: map[string]any{
					"id":             int32(5),
					"access_hash":    int64(77),
					"date":           int32(1),
					"admin_id":       int64(1),
					"participant_id": int64(2),
				},
			})
		case "messages.acceptEncryption":
			stateMu.Lock()
			state.gB, _ = request.Fields["g_b"].([]byte)
			gA := state.gA
			stateMu.Unlock()
			return schema.Builtin().Encode(tl.Dynamic{
				Name: "encryptedChat",
				Fields: map[string]any{
					"id":              int32(5),
					"access_hash":     int64(77),
					"date":            int32(1),
					"admin_id":        int64(1),
					"participant_id":  int64(2),
					"g_a_or_b":        gA,
					"key_fingerprint": request.Fields["key_fingerprint"],
				},
			})
		case "messages.sendEncrypted", "messages.sendEncryptedService":
			data, _ := request.Fields["data"].([]byte)
			stateMu.Lock()
			chatB := state.chatB
			stateMu.Unlock()
			if chatB == nil {
				return nil, secret.ErrSecret
			}
			decoded, err := chatB.HandleMessage(data)
			if err != nil {
				return nil, err
			}
			if decoded.Text == "" {
				return nil, secret.ErrSecret
			}
			if _, err := chatB.SendMessage(context.Background(), "wire reply", 0); err != nil {
				return nil, err
			}
			return schema.Builtin().Encode(tl.Dynamic{
				Name: "messages.sentEncryptedMessage",
				Fields: map[string]any{
					"date":      int32(2),
					"random_id": request.Fields["random_id"],
				},
			})
		case "capture":
			stateMu.Lock()
			state.inboxA = append(state.inboxA, request.Fields["data"].([]byte))
			stateMu.Unlock()
			return schema.Builtin().Encode(tl.Dynamic{Name: "messages.sentEncryptedMessage", Fields: map[string]any{"date": int32(2)}})
		}
		return bootstrap.FakeDefaultResult(request.Name)
	}
	server.SetHandler(handler)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	public, _ := server.PublicKey()
	authResult, err := bootstrap.CreateAuthKeyWithKeys(ctx, server.Addr(), bootstrap.Intermediate, false, 1, []core.RSAPublicKey{public}, rand.Reader)
	if err != nil {
		t.Fatalf("handshake: %v", err)
	}
	defer authResult.Close()
	policy := client.RetryPolicy{MaxAttempts: 3, Backoff: 20 * time.Millisecond, MaxFloodWait: 3 * time.Second}
	managed, err := client.NewManaged(client.Config{
		Endpoint:      authResult.Endpoint,
		Transport:     client.Intermediate,
		AuthKey:       authResult.AuthKey,
		ServerSalt:    authResult.ServerSalt,
		TimeOffset:    authResult.TimeOffset,
		APIID:         7,
		APIHash:       []byte("api-hash"),
		DeviceModel:   "test",
		SystemVersion: "test",
		AppVersion:    "test",
		Language:      "en",
	}, func(ctx context.Context, value client.Config) (client.RPCSession, error) {
		return client.Dial(ctx, value)
	}, nil, policy)
	if err != nil {
		t.Fatal(err)
	}
	defer managed.Close()

	user := tl.Dynamic{Name: "inputUser", Fields: map[string]any{"user_id": int64(2), "access_hash": int64(9)}}
	chatA, err := secret.RequestChat(ctx, managed, user, rand.Reader)
	if err != nil {
		t.Fatalf("request over wire: %v", err)
	}
	if chatA.ChatID() != 5 {
		t.Fatalf("chat id %d", chatA.ChatID())
	}

	stateMu.Lock()
	gA := state.gA
	stateMu.Unlock()
	requested := tl.Dynamic{
		Name: "encryptedChatRequested",
		Fields: map[string]any{
			"id":             int32(5),
			"access_hash":    int64(77),
			"date":           int32(1),
			"admin_id":       int64(1),
			"participant_id": int64(2),
			"g_a":            gA,
		},
	}
	bInvoker := &selfInvoker{handler: handler, fromB: true}
	chatB, err := secret.AcceptChat(ctx, bInvoker, requested, rand.Reader)
	if err != nil {
		t.Fatalf("accept: %v", err)
	}
	stateMu.Lock()
	state.chatB = chatB
	gB := state.gB
	stateMu.Unlock()
	if err := chatA.CompleteExchange(gB); err != nil {
		t.Fatalf("complete exchange: %v", err)
	}

	randomID, err := chatA.SendMessage(ctx, "hello over wire", 0)
	if err != nil {
		t.Fatalf("send over wire: %v", err)
	}
	if randomID == 0 {
		t.Fatal("zero random id")
	}
	stateMu.Lock()
	inboxA := state.inboxA
	stateMu.Unlock()
	if len(inboxA) != 1 {
		t.Fatalf("inbox A %d", len(inboxA))
	}
	decoded, err := chatA.HandleMessage(inboxA[0])
	if err != nil {
		t.Fatalf("handle over wire: %v", err)
	}
	if decoded.Text != "wire reply" {
		t.Fatalf("reply %q", decoded.Text)
	}
	t.Logf("secret-wire: handshake and message round-trip over fake MTProto wire ok, reply %q", decoded.Text)
}

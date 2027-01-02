package client

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"testing"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/views"
)

func typingDeclaration(t *testing.T) tl.Declaration {
	t.Helper()
	declaration, ok := schema.Builtin().Declaration("messages.setTyping")
	if !ok {
		t.Fatal("setTyping missing")
	}
	return declaration
}

func sendDeclaration(t *testing.T) tl.Declaration {
	t.Helper()
	declaration, ok := schema.Builtin().Declaration("messages.sendMessage")
	if !ok {
		t.Fatal("sendMessage missing")
	}
	return declaration
}

func mergeParams(base, extra Params) Params {
	merged := make(Params, len(base)+len(extra))
	for key, value := range base {
		merged[key] = value
	}
	for key, value := range extra {
		merged[key] = value
	}
	return merged
}

func TestPrepareParamsNormalizesValues(t *testing.T) {
	s := schema.Builtin()
	prepared, err := prepareParams(s, typingDeclaration(t), Params{
		"peer":       map[string]any{"_": "inputPeerSelf"},
		"action":     map[string]any{"_": "sendMessageTypingAction"},
		"top_msg_id": float64(7),
	})
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	peer, ok := prepared["peer"].(tl.Dynamic)
	if !ok || peer.Name != "inputPeerSelf" {
		t.Fatalf("peer = %#v", prepared["peer"])
	}
	action, ok := prepared["action"].(tl.Dynamic)
	if !ok || action.Name != "sendMessageTypingAction" {
		t.Fatalf("action = %#v", prepared["action"])
	}
	if prepared["top_msg_id"] != int32(7) {
		t.Fatalf("top_msg_id = %#v", prepared["top_msg_id"])
	}
}

func TestPrepareParamsRejectsBadInput(t *testing.T) {
	s := schema.Builtin()
	declaration := sendDeclaration(t)
	self := Params{"peer": map[string]any{"_": "inputPeerSelf"}}
	cases := []struct {
		name   string
		params Params
		want   string
	}{
		{"unknown field", mergeParams(self, Params{"message": "hi", "random_id": int64(1), "nope": int32(1)}), `unknown field "nope"`},
		{"missing required", mergeParams(self, Params{"message": "hi"}), `missing required field "random_id"`},
		{"wrong scalar type", mergeParams(self, Params{"message": int32(1), "random_id": int64(1)}), "want string"},
		{"wrong constructor", mergeParams(Params{"peer": map[string]any{"_": "user"}}, Params{"message": "hi", "random_id": int64(1)}), "produces User"},
		{"unknown constructor", mergeParams(Params{"peer": map[string]any{"_": "inputPeerPhoton"}}, Params{"message": "hi", "random_id": int64(1)}), "unknown constructor"},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			_, err := prepareParams(s, declaration, item.params)
			if err == nil || !errors.Is(err, ErrParam) {
				t.Fatalf("err = %v", err)
			}
			if !strings.Contains(err.Error(), item.want) {
				t.Fatalf("err = %v, want substring %q", err, item.want)
			}
		})
	}
}

func TestPrepareParamsBoolAndVectors(t *testing.T) {
	s := schema.Builtin()
	declaration, ok := s.Declaration("messages.deleteMessages")
	if !ok {
		t.Fatal("deleteMessages missing")
	}
	prepared, err := prepareParams(s, declaration, Params{
		"id":     []int32{1, 2, 3},
		"revoke": true,
	})
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	items, ok := prepared["id"].([]any)
	if !ok || len(items) != 3 || items[2] != int32(3) {
		t.Fatalf("id = %#v", prepared["id"])
	}
	if prepared["revoke"] != true {
		t.Fatalf("revoke = %#v", prepared["revoke"])
	}
}

func TestResultGetPath(t *testing.T) {
	result := &Result{value: tl.Dynamic{Name: "updates", Fields: map[string]any{
		"chats": []any{tl.Dynamic{Name: "chat", Fields: map[string]any{"id": int64(5)}}},
		"state": tl.Dynamic{Name: "updates.state", Fields: map[string]any{"pts": int32(9)}},
	}}}
	if got := result.Get("state.pts"); got != int32(9) {
		t.Fatalf("pts = %#v", got)
	}
	if got := result.Get("chats.0.id"); got != int64(5) {
		t.Fatalf("chat id = %#v", got)
	}
	if got := result.Get("state.missing"); got != nil {
		t.Fatalf("missing = %#v", got)
	}
	if got := result.Get("chats.9.id"); got != nil {
		t.Fatalf("oob = %#v", got)
	}
}

func TestAsConvertsKnownConstructors(t *testing.T) {
	dynamic, err := bootstrap.FakeDynamic("message", map[string]any{
		"id":      int32(42),
		"date":    int32(100),
		"message": "hello",
	})
	if err != nil {
		t.Fatal(err)
	}
	result := &Result{value: dynamic}
	converted, ok := As[views.Message](result)
	if !ok {
		t.Fatal("As[message] failed")
	}
	if id, _ := converted.ID(); id != 42 {
		t.Fatalf("id = %d", id)
	}
	if _, ok := As[views.User](result); ok {
		t.Fatal("message must not convert to user")
	}
	if _, ok := As[views.Message](nil); ok {
		t.Fatal("nil result must not convert")
	}
}

func TestSetSchemaSwitchesLayerAtomically(t *testing.T) {
	client := &Client{initialized: true}
	if client.ActiveLayer() != schema.BuiltinLayer() {
		t.Fatalf("default layer = %d", client.ActiveLayer())
	}
	next := schema.Builtin()
	if err := client.SetSchema(next, 999); err != nil {
		t.Fatalf("set: %v", err)
	}
	if client.ActiveLayer() != 999 || client.ActiveSchema() != next {
		t.Fatalf("layer=%d schema=%p", client.ActiveLayer(), client.ActiveSchema())
	}
	client.mu.Lock()
	stillInitialized := client.initialized
	client.mu.Unlock()
	if stillInitialized {
		t.Fatal("set schema must force re-initialization with the new layer")
	}
	if err := client.SetSchema(nil, 1000); err == nil {
		t.Fatal("nil schema must be rejected")
	}
	if err := client.SetSchema(next, 0); err == nil {
		t.Fatal("zero layer must be rejected")
	}
}

func TestDecodeResultKeepsUnknownBytes(t *testing.T) {
	client := &Client{}
	payload := []byte{0xef, 0xbe, 0xad, 0xde, 1, 2, 3, 4}
	value, matched, err := client.decodeResult(payload, "Updates")
	if err != nil || !matched {
		t.Fatalf("err=%v matched=%v", err, matched)
	}
	if value.Name != "Updates" || value.Fields["_"] != "unknownConstructor" {
		t.Fatalf("value = %#v", value)
	}
	raw, ok := value.Fields["_raw"].([]byte)
	if !ok || len(raw) != len(payload) {
		t.Fatalf("raw = %#v", value.Fields["_raw"])
	}
}

func TestInvokeEndToEndOverFake(t *testing.T) {
	key := make([]byte, 256)
	for index := range key {
		key[index] = byte(index + 1)
	}
	var salt [8]byte
	salt[0] = 7
	server, err := bootstrap.StartFake(bootstrap.FakeConfig{Handshake: true, AuthKey: key, Salt: salt})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	seen := make(chan tl.Dynamic, 1)
	server.SetHandler(func(request tl.Dynamic) ([]byte, error) {
		if request.Name == "messages.setTyping" {
			seen <- request
			payload, err := bootstrap.FakeDynamic("boolTrue", nil)
			if err != nil {
				return nil, err
			}
			return schema.Builtin().Encode(payload)
		}
		return bootstrap.FakeDefaultResult(request.Name)
	})
	public, _ := server.PublicKey()
	auth, err := bootstrap.CreateAuthKeyWithKeys(context.Background(), server.Addr(), bootstrap.Intermediate, false, 1, []core.RSAPublicKey{public}, rand.Reader)
	if err != nil {
		t.Fatalf("handshake: %v", err)
	}
	defer auth.Close()
	client, err := Dial(context.Background(), configFromAuth(auth))
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer client.Close()
	result, err := client.Invoke(context.Background(), "messages.setTyping", Params{
		"peer":   map[string]any{"_": "inputPeerSelf"},
		"action": map[string]any{"_": "sendMessageTypingAction"},
	})
	if err != nil {
		t.Fatalf("invoke: %v", err)
	}
	select {
	case request := <-seen:
		action, ok := request.Fields["action"].(tl.Dynamic)
		if !ok || action.Name != "sendMessageTypingAction" {
			t.Fatalf("action = %#v", action)
		}
	default:
		t.Fatal("wire fake did not observe messages.setTyping")
	}
	if result.Name() != "boolTrue" {
		t.Fatalf("result = %q", result.Name())
	}
	if result.Get("_") != nil {
		t.Fatal("unexpected unknown marker")
	}
}

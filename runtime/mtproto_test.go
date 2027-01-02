package runtime

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/updates"
)

type fakeMTProtoCaller struct {
	mu         sync.Mutex
	difference tl.Dynamic
	calls      []tl.Dynamic
	authorized bool
}

func (x *fakeMTProtoCaller) Call(ctx context.Context, value tl.Dynamic) (tl.Dynamic, error) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.calls = append(x.calls, value)
	if value.Name == "updates.getState" {
		return tl.Dynamic{Name: "updates.state", Fields: map[string]any{"pts": int32(1), "qts": int32(0), "date": int32(1), "seq": int32(0)}}, nil
	}
	if value.Name == "updates.getDifference" {
		return x.difference, nil
	}
	return tl.Dynamic{Name: "updates", Fields: map[string]any{}}, nil
}

func (x *fakeMTProtoCaller) AuthorizeBot(ctx context.Context, token []byte) (tl.Dynamic, error) {
	x.mu.Lock()
	x.authorized = len(token) != 0
	x.mu.Unlock()
	return tl.Dynamic{Name: "auth.authorization", Fields: map[string]any{}}, nil
}

func TestMTProtoAdapterRunSendAndErrors(t *testing.T) {
	message := tl.Dynamic{Name: "message", Fields: map[string]any{
		"id":      int32(7),
		"date":    int32(8),
		"peer_id": tl.Dynamic{Name: "peerUser", Fields: map[string]any{"user_id": int64(9)}},
		"from_id": tl.Dynamic{Name: "peerUser", Fields: map[string]any{"user_id": int64(10)}},
		"message": "hello",
	}}
	caller := &fakeMTProtoCaller{difference: tl.Dynamic{Name: "updates.difference", Fields: map[string]any{
		"other_updates": []any{tl.Dynamic{Name: "updateNewMessage", Fields: map[string]any{"message": message}}},
		"state":         tl.Dynamic{Name: "updates.state", Fields: map[string]any{"pts": int32(2), "qts": int32(0), "date": int32(2), "seq": int32(0)}},
	}}}
	state, err := updates.New(updates.Snapshot{})
	if err != nil {
		t.Fatal(err)
	}
	cache := entities.New()
	if err := cache.Put(entities.Entity{ID: 9, AccessHash: 10, Kind: entities.User}); err != nil {
		t.Fatal(err)
	}
	adapter, err := NewMTProtoAdapter(caller, state, cache, 100*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if err := adapter.AuthorizeBot(context.Background(), []byte("token")); err != nil {
		t.Fatal(err)
	}
	router := NewRouter()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var got Update
	if _, err := router.Handle(0, 0, func(ctx context.Context, update Update) error {
		got = update.Copy()
		cancel()
		return nil
	}, Type(KindMessage)); err != nil {
		t.Fatal(err)
	}
	client, err := NewClient(WithTransport(TransportMTProto), WithMTProto(adapter), WithRouter(router))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("run = %v", err)
	}
	if got.Transport != TransportMTProto || got.Message == nil || got.Message.Text.String() != "hello" || got.Message.Chat.ID != 9 || got.UserID() != 10 {
		t.Fatalf("update = %#v", got)
	}
	if _, err := client.Send(context.Background(), 9, FormattedText{Text: "hello", Entities: []Entity{{Type: "bold", Offset: 0, Length: 5}}}); err != nil {
		t.Fatal(err)
	}
	caller.mu.Lock()
	var sent tl.Dynamic
	for _, value := range caller.calls {
		if value.Name == "messages.sendMessage" {
			sent = value
		}
	}
	authorized := caller.authorized
	caller.mu.Unlock()
	if !authorized || sent.Name == "" || sent.Fields["message"] != "hello" || sent.Fields["entities"] == nil {
		t.Fatalf("send = %#v authorized=%t", sent, authorized)
	}
	if _, err := client.AnswerCallback(context.Background(), Bytes("id"), "", false); !errors.Is(err, ErrTransport) {
		t.Fatalf("callback error = %v", err)
	}
	if _, err := client.AnswerInline(context.Background(), Bytes("id"), []InlineResult{{ID: "one", Title: "one", Text: "one"}}, 0); !errors.Is(err, ErrTransport) {
		t.Fatalf("inline error = %v", err)
	}
}

func TestDecodeMTProtoUpdateVariants(t *testing.T) {
	callback, err := DecodeMTProtoUpdate(tl.Dynamic{Name: "updateBotCallbackQuery", Fields: map[string]any{
		"query_id": int64(1),
		"user_id":  int64(2),
		"peer":     tl.Dynamic{Name: "peerUser", Fields: map[string]any{"user_id": int64(3)}},
		"msg_id":   int32(4),
		"data":     []byte("data"),
	}})
	if err != nil || len(callback) != 1 || callback[0].CallbackQuery == nil || callback[0].CallbackQuery.Data.String() != "data" {
		t.Fatalf("callback = %#v %v", callback, err)
	}
	inline, err := DecodeMTProtoUpdate(tl.Dynamic{Name: "updateBotInlineQuery", Fields: map[string]any{"query_id": int64(1), "user_id": int64(2), "query": "q", "offset": ""}})
	if err != nil || len(inline) != 1 || inline[0].InlineQuery == nil || inline[0].InlineQuery.Query.String() != "q" {
		t.Fatalf("inline = %#v %v", inline, err)
	}
	unknown, err := DecodeMTProtoUpdate(tl.Dynamic{Name: "updateUnknown", Fields: map[string]any{}})
	if err != nil || unknown != nil {
		t.Fatalf("unknown = %#v %v", unknown, err)
	}
}

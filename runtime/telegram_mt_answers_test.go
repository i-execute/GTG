package runtime

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/updates"
)

type mtAnswerRecorder struct {
	calls []tl.Dynamic
	reply string
	fail  error
}

func (r *mtAnswerRecorder) Call(_ context.Context, v tl.Dynamic) (tl.Dynamic, error) {
	w, e := schema.Builtin().Encode(v)
	if e != nil {
		return tl.Dynamic{}, e
	}
	d, u, e := schema.Builtin().Decode(w)
	if e != nil || u != nil {
		return tl.Dynamic{}, errors.New("bad runtime query")
	}
	r.calls = append(r.calls, d)
	return tl.Dynamic{Name: r.reply}, r.fail
}
func TestTelegramMTProtoCallbackAndInlineAnswers(t *testing.T) {
	r := &mtAnswerRecorder{reply: "boolTrue"}
	state, e := updates.New(updates.Snapshot{})
	if e != nil {
		t.Fatal(e)
	}
	a, e := NewMTProtoAdapter(r, state, entities.New(), time.Second)
	if e != nil {
		t.Fatal(e)
	}
	c, e := NewClient(WithTransport(TransportMTProto), WithMTProto(a), WithRouter(NewRouter()))
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	result, e := c.AnswerCallback(ctx, Bytes("454"), "Готово", true)
	if e != nil {
		t.Fatal(e)
	}
	ok, e := result.Bool()
	if !ok || e != nil {
		t.Fatal(ok, e)
	}
	got := r.calls[0]
	if got.Name != "messages.setBotCallbackAnswer" || got.Fields["query_id"] != int64(454) || got.Fields["alert"] != true || got.Fields["message"] != "Готово" {
		t.Fatalf("callback: %+v", got)
	}
	r.reply = "boolFalse"
	result, e = c.AnswerInline(ctx, Bytes("-945"), []InlineResult{{ID: "first", Title: "Заголовок", Text: "Ответ", Description: "Описание", URL: "https://example.invalid/item"}}, 2*time.Second)
	if e != nil {
		t.Fatal(e)
	}
	ok, e = result.Bool()
	if ok || e != nil {
		t.Fatal(ok, e)
	}
	got = r.calls[1]
	if got.Name != "messages.setInlineBotResults" || got.Fields["query_id"] != int64(-945) || got.Fields["cache_time"] != int32(2) {
		t.Fatalf("inline: %+v", got)
	}
	items, ok := got.Fields["results"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("items: %v", items)
	}
	item := items[0].(tl.Dynamic)
	if item.Name != "inputBotInlineResult" || item.Fields["id"] != "first" || item.Fields["title"] != "Заголовок" || item.Fields["send_message"].(tl.Dynamic).Fields["message"] != "Ответ" {
		t.Fatalf("article: %+v", item)
	}
	r.reply = "notABoolean"
	if _, e = c.AnswerInline(ctx, Bytes("1"), nil, 0); !errors.Is(e, ErrMTProto) {
		t.Fatalf("unexpected result: %v", e)
	}
	r.fail = errors.New("test RPC error")
	if _, e = c.AnswerCallback(ctx, Bytes("1"), "", false); !errors.Is(e, r.fail) {
		t.Fatalf("lost RPC error: %v", e)
	}
}

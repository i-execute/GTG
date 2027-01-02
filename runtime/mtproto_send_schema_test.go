package runtime

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/updates"
)

type pinnedRuntimeCaller struct {
	activeRuntimeCaller
	bound int
}

func (p *pinnedRuntimeCaller) BindSchema() (*tl.Schema, func(context.Context, tl.Dynamic) (tl.Dynamic, error)) {
	active := p.active
	return active, func(ctx context.Context, q tl.Dynamic) (tl.Dynamic, error) {
		if active != p.active {
			return tl.Dynamic{}, ErrMTProto
		}
		p.bound++
		return p.fakeMTProtoCaller.Call(ctx, q)
	}
}

func makePinnedRuntime(t *testing.T, active *tl.Schema) (*MTProtoAdapter, *pinnedRuntimeCaller) {
	t.Helper()
	state, e := updates.New(updates.Snapshot{})
	if e != nil {
		t.Fatal(e)
	}
	c := &pinnedRuntimeCaller{activeRuntimeCaller: activeRuntimeCaller{active: active}}
	cache := entities.New()
	if e := cache.Put(entities.Entity{Kind: entities.User, ID: 7, AccessHash: 77}); e != nil {
		t.Fatal(e)
	}
	a, e := NewMTProtoAdapter(c, state, cache, 100*time.Millisecond)
	if e != nil {
		t.Fatal(e)
	}
	return a, c
}
func TestRuntimeSendTextKeepsFutureFormattingWithoutStaleFlag(t *testing.T) {
	active := shiftedMediaSchema(t, "messages.sendMessage", map[string]int{"entities": 30})
	a, c := makePinnedRuntime(t, active)
	r, e := NewClient(WithTransport(TransportMTProto), WithMTProto(a), WithRouter(NewRouter()))
	if e != nil {
		t.Fatal(e)
	}
	txt := FormattedText{Text: "A😀", Entities: []Entity{{Type: "bold", Offset: 1, Length: 2}}}
	if _, e = r.Send(t.Context(), 7, txt); e != nil {
		t.Fatal(e)
	}
	if c.bound != 1 || len(c.calls) != 1 {
		t.Fatal(c.bound, len(c.calls))
	}
	b, e := active.Encode(c.calls[0])
	if e != nil {
		t.Fatal(e)
	}
	w, u, e := active.Decode(b)
	if e != nil || u != nil || w.Fields["flags"] != int32(1<<30) {
		t.Fatal(w, u, e)
	}
	c.active = shiftedMediaSchema(t, "messages.sendMessage", map[string]int{"entities": -1})
	if _, e = r.Send(t.Context(), 7, txt); !errors.Is(e, ErrMTProto) || c.bound != 1 {
		t.Fatal(e, c.bound)
	}
}
func TestRuntimeMediaAndAlbumCheckBeforeAnyOutboundCall(t *testing.T) {
	active := shiftedMediaSchema(t, "inputMediaPhoto", map[string]int{"ttl_seconds": -1})
	a, c := makePinnedRuntime(t, active)
	msg := activePhoto()
	msg.Media.Source = tl.Dynamic{Name: "messageMediaPhoto", Fields: map[string]any{"ttl_seconds": int32(60)}}
	if _, e := a.CopyMedia(t.Context(), 7, &msg, 3); !errors.Is(e, ErrInputMedia) {
		t.Fatal(e)
	}
	if _, e := a.CopyAlbum(t.Context(), 7, []Message{msg, msg}, []int64{3, 4}); !errors.Is(e, ErrInputMedia) {
		t.Fatal(e)
	}
	if c.bound != 0 || len(c.calls) != 0 {
		t.Fatal(c.calls)
	}
	c.active = shiftedMediaSchema(t, "inputMediaPhoto", map[string]int{"ttl_seconds": 28})
	if _, e := a.CopyMedia(t.Context(), 7, &msg, 3); e != nil {
		t.Fatal(e)
	}
	if _, e := a.CopyAlbum(t.Context(), 7, []Message{msg, msg}, []int64{3, 4}); e != nil {
		t.Fatal(e)
	}
	if c.bound != 2 || c.calls[0].Name != "messages.sendMedia" || c.calls[1].Name != "messages.sendMultiMedia" {
		t.Fatal(c.calls)
	}
}
func TestRuntimeAnswersCannotLoseAlertOrInlineResultURL(t *testing.T) {
	active := shiftedMediaSchema(t, "messages.setBotCallbackAnswer", map[string]int{"alert": -1})
	a, c := makePinnedRuntime(t, active)
	if _, e := a.AnswerCallback(t.Context(), telegramText("7"), "notice", true); !errors.Is(e, ErrMTProto) {
		t.Fatal(e)
	}
	c.active = shiftedMediaSchema(t, "inputBotInlineResult", map[string]int{"url": -1})
	if _, e := a.AnswerInline(t.Context(), telegramText("8"), []InlineResult{{ID: "9", Title: "x", Text: "content", URL: "https://example.test/"}}, 0); !errors.Is(e, ErrMTProto) {
		t.Fatal(e)
	}
	if c.bound != 0 || len(c.calls) != 0 {
		t.Fatal(c.calls)
	}
}
func TestUserTextIsNotSilentlyReplacedOnEitherTransport(t *testing.T) {
	var count atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		count.Add(1)
		w.Write([]byte(`{"ok":true,"result":true}`))
	}))
	defer server.Close()
	bot, e := NewClient(WithTransport(TransportBotAPI), WithBotAPI(newBotClient(t, server)), WithRouter(NewRouter()))
	if e != nil {
		t.Fatal(e)
	}
	a, c := makePinnedRuntime(t, shiftedMediaSchema(t, "messages.sendMessage", map[string]int{}))
	text := Plain(string([]byte{'a', 0xff, 'b'}))
	if _, e := bot.Send(t.Context(), 7, text); !errors.Is(e, ErrFormat) {
		t.Fatal(e)
	}
	if e := a.Send(t.Context(), 7, text); !errors.Is(e, ErrFormat) {
		t.Fatal(e)
	}
	if c.bound != 0 || count.Load() != 0 {
		t.Fatal(c.bound, count.Load())
	}
}

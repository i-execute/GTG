package runtime

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/updates"
)

type changesInsideCall struct {
	activeRuntimeCaller
	next *tl.Schema
}

func (c *changesInsideCall) Call(ctx context.Context, q tl.Dynamic) (tl.Dynamic, error) {
	c.active = c.next
	return c.fakeMTProtoCaller.Call(ctx, q)
}

func TestRuntimeMutableUnboundCallerCannotSendAcrossGeneration(t *testing.T) {
	c := &changesInsideCall{activeRuntimeCaller: activeRuntimeCaller{active: schema.Builtin()}, next: shiftedMediaSchema(t, "messages.sendMessage", map[string]int{"entities": -1})}
	st, _ := updates.New(updates.Snapshot{})
	cache := entities.New()
	if e := cache.Put(entities.Entity{Kind: entities.User, ID: 7, AccessHash: 77}); e != nil {
		t.Fatal(e)
	}
	a, e := NewMTProtoAdapter(c, st, cache, time.Second)
	if e != nil {
		t.Fatal(e)
	}
	txt := FormattedText{Text: "x", Entities: []Entity{{Type: "bold", Offset: 0, Length: 1}}}
	if e = a.Send(t.Context(), 7, txt); !errors.Is(e, ErrMTProto) || len(c.calls) != 0 || !strings.Contains(e.Error(), "BindSchema") {
		t.Fatalf("unbound external transport received a previously validated request: calls=%d err=%v", len(c.calls), e)
	}
}
func TestRuntimeCheckedErrorIdentifiesUnrepresentableField(t *testing.T) {
	a, _ := makePinnedRuntime(t, shiftedMediaSchema(t, "messages.setBotCallbackAnswer", map[string]int{"alert": -1}))
	_, e := a.AnswerCallback(t.Context(), telegramText("7"), "notice", true)
	if !errors.Is(e, ErrMTProto) || !errors.Is(e, ErrInputMedia) || !strings.Contains(e.Error(), "messages.setBotCallbackAnswer.alert") {
		t.Fatal(e)
	}
}

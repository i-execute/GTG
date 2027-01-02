package gtg

import (
	"context"
	"errors"
	"github.com/i-execute/GTG/entities"
	"testing"

	"github.com/i-execute/GTG/runtime"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/views"
)

func TestPublicFormattedSendEditRoundTrip(t *testing.T) {
	caller := &fakeCaller{reg: schema.BuiltinRegistry()}
	bot, e := NewBot(WithTransport(MTProto), WithMTProto(caller), WithBotToken("fixture"), WithAPI(1, "fixture"))
	if e != nil {
		t.Fatal(e)
	}
	user, e := NewUser(WithUserMTProto(caller))
	if e != nil {
		t.Fatal(e)
	}
	peer, e := views.InputPeerSelf(caller.reg)
	if e != nil {
		t.Fatal(e)
	}
	txt, e := runtime.FormatHTML(`<blockquote expandable>ab</blockquote><tg-emoji emoji-id="742">😀</tg-emoji>`)
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	send := []func(runtime.FormattedText) error{
		func(x runtime.FormattedText) error { _, e := bot.Send(ctx, peer, x); return e },
		func(x runtime.FormattedText) error { _, e := bot.Edit(ctx, peer, 1, x); return e },
		func(x runtime.FormattedText) error { _, e := user.Send(ctx, peer, x); return e },
		func(x runtime.FormattedText) error { _, e := user.SendSaved(ctx, x); return e },
	}
	for _, fn := range send {
		if err := fn(txt); err != nil {
			t.Fatal(err)
		}
		wire, e := tlpack.Encode(caller.objects[len(caller.objects)-1])
		if e != nil {
			t.Fatal(e)
		}
		method, unknown, e := schema.Builtin().Decode(wire)
		if e != nil || unknown != nil {
			t.Fatalf("decode: %v %v", unknown, e)
		}
		ents, ok := method.Fields["entities"].([]any)
		if !ok || len(ents) != 2 {
			t.Fatalf("%s discarded formatted entities %v", method.Name, method.Fields["entities"])
		}
		first, second := ents[0].(tl.Dynamic), ents[1].(tl.Dynamic)
		if first.Name != "messageEntityBlockquote" || first.Fields["collapsed"] != true || second.Name != "messageEntityCustomEmoji" || second.Fields["document_id"] != int64(742) || second.Fields["length"] != int32(2) {
			t.Fatalf("entity metadata lost: %+v", ents)
		}
		n := len(caller.objects)
		for _, invalid := range []runtime.FormattedText{{Text: "a", Entities: []runtime.Entity{{Type: "bold", Offset: 0, Length: 2}}}, {Text: "😀", Entities: []runtime.Entity{{Type: "bold", Offset: 1, Length: 1}}}, {Text: "a", Entities: []runtime.Entity{{Type: "unknown", Offset: 0, Length: 1}}}} {
			if e := fn(invalid); !errors.Is(e, runtime.ErrFormat) {
				t.Fatalf("bad format: %v", e)
			}
		}
		if len(caller.objects) != n {
			t.Fatal("invalid formatted request was sent")
		}
	}
}
func TestPublicMentionLookupUsesTypedUserCache(t *testing.T) {
	c := entities.New()
	c.Put(entities.Entity{Kind: entities.Channel, ID: 18, AccessHash: 33})
	call := &fakeCaller{reg: schema.BuiltinRegistry()}
	u, err := NewUser(WithUserMTProto(call), WithUserEntityCache(c))
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewBot(WithTransport(MTProto), WithMTProto(call), WithBotToken("fixture"), WithAPI(1, "fixture"), WithBotEntityCache(c))
	if err != nil {
		t.Fatal(err)
	}
	p, _ := views.InputPeerSelf(call.reg)
	m := runtime.FormattedText{Text: "A", Entities: []runtime.Entity{{Type: "text_mention", Offset: 0, Length: 1, User: &runtime.User{ID: 18}}}}
	if _, err = u.SendSaved(context.Background(), m); !errors.Is(err, runtime.ErrFormat) {
		t.Fatal(err)
	}
	if len(call.objects) != 0 {
		t.Fatal("unresolved mention made RPC")
	}
	c.Put(entities.Entity{Kind: entities.User, ID: 18, AccessHash: 44})
	if _, err = u.SendSaved(context.Background(), m); err != nil {
		t.Fatal(err)
	}
	if _, err = b.Edit(context.Background(), p, 2, m); err != nil {
		t.Fatal(err)
	}
	for _, obj := range call.objects {
		wire, e := tlpack.Encode(obj)
		if e != nil {
			t.Fatal(e)
		}
		req, _, e := schema.Builtin().Decode(wire)
		if e != nil {
			t.Fatal(e)
		}
		ent := req.Fields["entities"].([]any)[0].(tl.Dynamic)
		target := ent.Fields["user_id"].(tl.Dynamic)
		if target.Name != "inputUser" || target.Fields["access_hash"] != int64(44) {
			t.Fatal(target)
		}
	}
}

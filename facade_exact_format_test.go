package gtg

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/i-execute/GTG/runtime"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/views"
)

func TestStrictFacadeFormattingPreservesDynamicNativeSpanOrDoesNotSend(t *testing.T) {
	ds := schema.Builtin().Declarations()
	for i, d := range ds {
		if d.Name == "messageEntityBold" {
			ds[i].Fields = append(ds[i].Fields, tl.Field{Name: "style_token", Type: "bytes", Flag: -1})
			break
		}
	}
	active, err := tl.Build(ds)
	if err != nil {
		t.Fatal(err)
	}
	reg, err := tlpack.Compile(ds)
	if err != nil {
		t.Fatal(err)
	}
	span := tl.Dynamic{Name: "messageEntityBold", Fields: map[string]any{"offset": int32(0), "length": int32(1), "style_token": []byte{7, 9}}}
	msg := runtime.DecodeMTProtoMessageWithSchema(tl.Dynamic{Name: "message", Fields: map[string]any{"id": int32(3), "peer_id": tl.Dynamic{Name: "peerUser", Fields: map[string]any{"user_id": int64(1)}}, "date": int32(1), "message": "x", "entities": []any{span}}}, active)
	if msg == nil || len(msg.Entities) != 1 {
		t.Fatal("message formatting was not decoded")
	}
	text := runtime.FormattedText{Text: msg.Text.String(), Entities: msg.Entities}
	wire, err := active.EncodeStrict(span)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name          string
		strict, stale bool
	}{{"checked-new", true, false}, {"checked-old", true, true}, {"legacy-old", false, true}} {
		t.Run(test.name, func(t *testing.T) {
			target, dec := reg, active
			if test.stale {
				target, dec = schema.BuiltinRegistry(), schema.Builtin()
			}
			call := &fakeCaller{reg: target}
			bo := []BotOption{WithTransport(MTProto), WithMTProto(call), WithAPI(123, "fixture"), WithBotToken("fixture")}
			uo := []UserOption{WithUserMTProto(call)}
			if test.strict {
				bo = append(bo, WithBotStrictFormatting())
				uo = append(uo, WithUserStrictFormatting())
			}
			b, err := NewBot(bo...)
			if err != nil {
				t.Fatal(err)
			}
			u, err := NewUser(uo...)
			if err != nil {
				t.Fatal(err)
			}
			peer, err := views.InputPeerSelf(target)
			if err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			for _, send := range []func() error{
				func() error { _, e := b.Send(ctx, peer, text); return e }, func() error { _, e := b.Edit(ctx, peer, 5, text); return e },
				func() error { _, e := u.Send(ctx, peer, text); return e }, func() error { _, e := u.SendSaved(ctx, text); return e },
			} {
				before := len(call.objects)
				err := send()
				if test.stale && test.strict {
					if !errors.Is(err, tlpack.ErrCodec) || len(call.objects) != before {
						t.Fatalf("stale send: err=%v writes=%d", err, len(call.objects)-before)
					}
					continue
				}
				if err != nil || len(call.objects) != before+1 {
					t.Fatal(err)
				}
				encoded, err := target.EncodeTo(nil, call.objects[before])
				if err != nil {
					t.Fatal(err)
				}
				req, unknown, err := dec.Decode(encoded)
				if err != nil || unknown != nil {
					t.Fatal(unknown, err)
				}
				got := req.Fields["entities"].([]any)[0].(tl.Dynamic)
				if test.strict {
					out, e := active.EncodeStrict(got)
					if e != nil || !bytes.Equal(wire, out) {
						t.Fatal(got, e)
					}
				} else if _, ok := got.Fields["style_token"]; ok {
					t.Fatal("unexpected legacy extension")
				}
			}
		})
	}
}

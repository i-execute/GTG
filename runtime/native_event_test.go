package runtime

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/updates"
)

func TestTypedNativeEventKeepsFutureWrapperFieldsWithoutAliasing(t *testing.T) {
	ds := schema.Builtin().Declarations()
	for i := range ds {
		if ds[i].Name == "updateBusinessBotCallbackQuery" {
			ds[i].Constructor = 0x22dc68f1
			ds[i].Fields = append(ds[i].Fields, tl.Field{Name: "future_extension", Type: "flags.25?bytes", Flag: 25})
		}
	}
	active, err := tl.Build(ds)
	if err != nil {
		t.Fatal(err)
	}
	m := retainedValue(t, "message", map[string]any{"id": int32(21), "peer_id": retainedValue(t, "peerUser", map[string]any{"user_id": int64(42)}), "message": "sample"})
	x := retainedValue(t, "updateBusinessBotCallbackQuery", map[string]any{"connection_id": "acct-A", "query_id": int64(12), "user_id": int64(13), "message": m, "chat_instance": int64(99), "data": []byte("example")})
	x.Fields["future_extension"] = []byte{0, 99, 255, 1}
	wire, err := active.Encode(x)
	if err != nil {
		t.Fatal(err)
	}
	x, unknown, err := active.Decode(wire)
	if err != nil || unknown != nil {
		t.Fatal(unknown, err)
	}
	page := retainedValue(t, "updates.difference", map[string]any{"other_updates": []any{x}, "state": retainedValue(t, "updates.state", map[string]any{"pts": int32(13), "qts": int32(0), "date": int32(15)})})
	caller := &activeRuntimeCaller{fakeMTProtoCaller: fakeMTProtoCaller{difference: page}, active: active}
	state, _ := updates.New(updates.Snapshot{PTS: 12, Date: 14})
	a, _ := NewMTProtoAdapter(caller, state, entities.New(), 100*time.Millisecond)
	a.OnUnhandled(func(context.Context, tl.Dynamic) error {
		return errors.New("already-typed callback also dispatched as unknown")
	})
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var saved Update
	typed := 0
	err = a.Run(ctx, func(_ context.Context, u Update) error {
		typed++
		if u.CallbackQuery == nil || u.CallbackQuery.Message.ID != 21 {
			return errors.New("typed callback lost")
		}
		if raw, ok := u.NativeEvent(); !ok {
			return errors.New("no native event")
		} else {
			clear(raw.Fields["future_extension"].([]byte))
			clear(raw.Fields["message"].(tl.Dynamic).Fields)
		}
		saved = u.Copy()
		clear(u.CallbackQuery.Message.Attrs)
		cancel()
		return nil
	})
	if !errors.Is(err, context.Canceled) || typed != 1 {
		t.Fatal(typed, err)
	}
	clear(x.Fields["future_extension"].([]byte))
	clear(x.Fields)
	original, ok := saved.NativeEvent()
	if !ok {
		t.Fatal("missing saved event")
	}
	out, err := active.Encode(original)
	if err != nil || !bytes.Equal(wire, out) {
		t.Fatal(err, out, wire)
	}
	if _, ok := (Update{Transport: TransportBotAPI}).NativeEvent(); ok {
		t.Fatal("Bot API masquerades as native")
	}
}

func BenchmarkNativeEventEnvelopeProjection(b *testing.B) {
	s := schema.Builtin()
	peer := tl.Dynamic{Name: "peerUser", Fields: map[string]any{"user_id": int64(42)}}
	msg := func(text string, extra map[string]any) tl.Dynamic {
		f := map[string]any{"id": int32(123), "flags": int32(0), "flags2": int32(0), "peer_id": peer, "date": int32(12), "message": text}
		for k, v := range extra {
			f[k] = v
		}
		return tl.Dynamic{Name: "updateNewMessage", Fields: map[string]any{"pts": int32(11), "pts_count": int32(1), "message": tl.Dynamic{Name: "message", Fields: f}}}
	}
	source := tl.Dynamic{Name: "photo", Fields: map[string]any{"flags": int32(0), "id": int64(16), "access_hash": int64(94), "file_reference": []byte{6, 4, 0, 2}, "date": int32(12), "sizes": []any{tl.Dynamic{Name: "photoSize", Fields: map[string]any{"type": "x", "w": int32(1200), "h": int32(800), "size": int32(100)}}}, "dc_id": int32(2)}}
	image := tl.Dynamic{Name: "messageMediaPhoto", Fields: map[string]any{"flags": int32(1), "photo": source}}
	for _, tc := range []struct {
		name  string
		input tl.Dynamic
	}{{"text", msg("hello", nil)}, {"photo", msg("caption", map[string]any{"flags": int32(1 << 9), "media": image})}} {
		b.Run(tc.name, func(b *testing.B) {
			data, err := s.Encode(tc.input)
			if err != nil {
				b.Fatal(err)
			}
			v, u, err := s.Decode(data)
			if err != nil || u != nil {
				b.Fatal(err, u)
			}
			for _, mode := range []struct {
				name    string
				project func(tl.Dynamic, *tl.Schema) ([]Update, error)
			}{{"typed-only", projectMTProtoUpdate}, {"owned-envelope", DecodeMTProtoUpdateWithSchema}} {
				b.Run(mode.name, func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						out, err := mode.project(v, s)
						if err != nil || len(out) != 1 {
							b.Fatal(err)
						}
					}
				})
			}
		})
	}
}

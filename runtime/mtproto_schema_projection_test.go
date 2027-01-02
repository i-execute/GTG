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

type activeRuntimeCaller struct {
	fakeMTProtoCaller
	active *tl.Schema
}

func (c *activeRuntimeCaller) ActiveSchema() *tl.Schema { return c.active }

func futureMessageSchema(t *testing.T) *tl.Schema {
	t.Helper()
	ds := schema.Builtin().Declarations()
	for i := range ds {
		if ds[i].Name == "message" {
			ds[i].Constructor = 0x13ba38ba
			ds[i].Fields = append(ds[i].Fields, tl.Field{Name: "future_runtime_note", Type: "flags2.30?string", Flag: 30})
		}
	}
	s, e := tl.Build(ds)
	if e != nil {
		t.Fatal(e)
	}
	return s
}

func TestRuntimeRawMessageUsesCallerActiveSchema(t *testing.T) {
	active := futureMessageSchema(t)
	m := retainedValue(t, "message", map[string]any{"peer_id": retainedValue(t, "peerUser", map[string]any{"user_id": int64(42)}), "id": int32(21), "message": "sample"})
	m.Fields["future_runtime_note"] = "preserve through runtime"
	wire, e := active.Encode(m)
	if e != nil {
		t.Fatal(e)
	}
	decoded, u, e := active.Decode(wire)
	if e != nil || u != nil {
		t.Fatal(e, u)
	}
	diff := retainedValue(t, "updates.difference", map[string]any{"new_messages": []any{decoded}, "state": retainedValue(t, "updates.state", map[string]any{"pts": int32(11), "date": int32(7)})})
	state, _ := updates.New(updates.Snapshot{PTS: 10, Date: 6})
	caller := &activeRuntimeCaller{fakeMTProtoCaller: fakeMTProtoCaller{difference: diff}, active: active}
	a, e := NewMTProtoAdapter(caller, state, entities.New(), 100*time.Millisecond)
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var got *Message
	e = a.Run(ctx, func(_ context.Context, u Update) error { got = u.Copy().Message; cancel(); return nil })
	if !errors.Is(e, context.Canceled) || got == nil {
		t.Fatal(got, e)
	}
	if !bytes.Equal(got.Raw, wire) {
		t.Fatalf("wrong active constructor: got %x expected %x", got.Raw[:min(4, len(got.Raw))], wire[:4])
	}
	out, unknown, e := active.Decode(got.Raw)
	if e != nil || unknown != nil || out.Fields["future_runtime_note"] != "preserve through runtime" {
		t.Fatal(e, unknown, out)
	}
}

func TestExplicitSchemaProjectsNestedBusinessMessage(t *testing.T) {
	active := futureMessageSchema(t)
	msg := retainedValue(t, "message", map[string]any{"peer_id": retainedValue(t, "peerUser", map[string]any{"user_id": int64(42)}), "id": int32(21), "message": "sample"})
	msg.Fields["future_runtime_note"] = "explicit"
	value := tl.Dynamic{Name: "updateBusinessBotCallbackQuery", Fields: map[string]any{"query_id": int64(6), "user_id": int64(5), "connection_id": "abc", "message": msg}}
	out, e := DecodeMTProtoUpdateWithSchema(value, active)
	if e != nil || len(out) != 1 || out[0].CallbackQuery == nil {
		t.Fatal(out, e)
	}
	want, e := active.Encode(msg)
	if e != nil {
		t.Fatal(e)
	}
	for _, m := range []*Message{out[0].CallbackQuery.Message, DecodeMTProtoMessageWithSchema(msg, active)} {
		if m == nil || !bytes.Equal(m.Raw, want) {
			t.Fatalf("missing active wire: %v", m)
		}
	}
}

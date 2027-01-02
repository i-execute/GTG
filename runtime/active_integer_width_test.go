package runtime

import (
	"errors"
	"math"
	"testing"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func TestBoundRuntimeSendsUsingHistoricalPeerWidth(t *testing.T) {
	ds := schema.Builtin().Declarations()
	for i := range ds {
		for j := range ds[i].Fields {
			f := &ds[i].Fields[j]
			if ds[i].Name == "inputPeerChannel" && f.Name == "channel_id" {
				f.Type = "int"
			}
		}
	}
	active, err := tl.Build(ds)
	if err != nil {
		t.Fatal(err)
	}
	a, c := makePinnedRuntime(t, active)
	const marker = int64(1000000000000)
	for _, id := range []int64{22, math.MaxInt32, math.MaxInt32 + 1} {
		if err := a.cache.Put(entities.Entity{Kind: entities.Channel, ID: id, AccessHash: 0x7ffffffff}); err != nil {
			t.Fatal(err)
		}
		before := c.bound
		err := a.Send(t.Context(), -marker-id, Plain("old layer"))
		if id > math.MaxInt32 {
			if !errors.Is(err, ErrMTProto) || c.bound != before {
				t.Fatalf("truncation or send: calls=%d err=%v", c.bound-before, err)
			}
			continue
		}
		if err != nil || c.bound != before+1 {
			t.Fatalf("id=%d err=%v calls=%d", id, err, c.bound-before)
		}
		in := c.calls[before].Fields["peer"].(tl.Dynamic)
		if in.Fields["channel_id"] != int32(id) || in.Fields["access_hash"] != int64(0x7ffffffff) {
			t.Fatalf("wrong old peer: %#v", in)
		}
	}
	c.active = schema.Builtin()
	if err := a.Send(t.Context(), -marker-math.MaxInt32-1, Plain("modern layer")); err != nil {
		t.Fatal(err)
	}
	if x := c.calls[len(c.calls)-1].Fields["peer"].(tl.Dynamic).Fields["channel_id"]; x != int64(math.MaxInt32+1) {
		t.Fatal(x)
	}
}

func TestActiveProjectionKeepsOnlyExactIntegerConversions(t *testing.T) {
	s, err := tl.Build([]tl.Declaration{{Name: "width", Result: "Width", Constructor: 123, Fields: []tl.Field{{Name: "flags", Type: "#", Flag: -1}, {Name: "narrow", Type: "flags.0?int", Flag: 0}, {Name: "wide", Type: "long", Flag: -1}}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int64{math.MinInt32 - 1, math.MinInt32, -1, 0, math.MaxInt32, math.MaxInt32 + 1} {
		in := tl.Dynamic{Name: "width", Fields: map[string]any{"narrow": n, "wide": int32(-7)}}
		out, e := checkedMediaRequest(s, in)
		if n < math.MinInt32 || n > math.MaxInt32 {
			if !errors.Is(e, ErrInputMedia) {
				t.Fatalf("n=%d: %v", n, e)
			}
		} else if e != nil || out.Fields["narrow"] != int32(n) || out.Fields["wide"] != int64(-7) {
			t.Fatalf("n=%d: %#v %v", n, out, e)
		}
		if in.Fields["narrow"] != n || in.Fields["wide"] != int32(-7) {
			t.Fatal("mutation")
		}
	}
	in := tl.Dynamic{Name: "width", Fields: map[string]any{"narrow": float64(3), "wide": int64(1)}}
	if _, e := checkedMediaRequest(s, in); !errors.Is(e, ErrInputMedia) {
		t.Fatal(e)
	}
	in.Fields["narrow"] = int64(5)
	if _, e := s.EncodeStrict(in); e == nil {
		t.Fatal("generic codec accepted wrong-width input")
	}
}

package tl_test

import (
	"bytes"
	"testing"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func msgFixture() tl.Dynamic {
	return tl.Dynamic{Name: "message", Fields: map[string]any{"id": int32(42), "peer_id": tl.Dynamic{Name: "peerUser", Fields: map[string]any{"user_id": int64(7)}}, "date": int32(1), "message": "sample", "out": true}}
}
func BenchmarkDynamicMessageEncode(b *testing.B) {
	s := schema.Builtin()
	m := msgFixture()
	b.ReportAllocs()
	for b.Loop() {
		wire, err := s.Encode(m)
		if err != nil || len(wire) == 0 {
			b.Fatal(err)
		}
	}
}
func TestWrongBoxedTypeInMessage(t *testing.T) {
	s := schema.Builtin()
	m := msgFixture()
	m.Fields["peer_id"] = tl.Dynamic{Name: "inputUserSelf"}
	if _, err := s.Encode(m); err == nil {
		t.Fatal("Peer accepted InputUser")
	}
	good, err := s.Encode(msgFixture())
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = s.DecodeExpect(good, "User"); err == nil {
		t.Fatal("User accepted Message")
	}
	p, err := s.Encode(tl.Dynamic{Name: "inputUserSelf"})
	if err != nil {
		t.Fatal(err)
	}
	old, err := s.Encode(msgFixture().Fields["peer_id"].(tl.Dynamic))
	if err != nil {
		t.Fatal(err)
	}
	bad := bytes.Replace(good, old, p, 1)
	if _, _, err = s.Decode(bad); err == nil {
		t.Fatal("Peer decoded InputUser")
	}
}

func TestDeclarationViewsOwnTheirFields(t *testing.T) {
	input := []tl.Declaration{{Name: "item", Constructor: 2468, Result: "Item", Fields: []tl.Field{{Name: "a", Type: "int", Flag: -1}}}, {Name: "other", Constructor: 2469, Result: "Other", Fields: []tl.Field{{Name: "b", Type: "long", Flag: -1}}}}
	s, err := tl.Build(input)
	if err != nil {
		t.Fatal(err)
	}
	input[0].Fields[0].Type = "long"
	lookup := []func() tl.Declaration{
		func() tl.Declaration { d, _ := s.Declaration("item"); return d },
		func() tl.Declaration { d, _ := s.Constructor(2468); return d },
		func() tl.Declaration { return s.Result("Item")[0] },
		func() tl.Declaration { return s.Declarations()[0] },
	}
	for i, f := range lookup {
		d := f()
		if d.Fields[0].Name != "a" || d.Fields[0].Type != "int" {
			t.Fatalf("metadata changed via lookup %d: %+v", i, d)
		}
		d.Fields[0] = tl.Field{Name: "b", Type: "bytes", Flag: -1}
	}
	raw, err := s.Encode(tl.Dynamic{Name: "item", Fields: map[string]any{"a": int32(88)}})
	if err != nil || len(raw) != 8 {
		t.Fatalf("wire drift: %x %v", raw, err)
	}
	all := s.Declarations()
	all[0].Fields = append(all[0].Fields, tl.Field{Name: "clobbered"})
	if all[1].Fields[0].Name != "b" {
		t.Fatal("append overwrote next declaration")
	}
}

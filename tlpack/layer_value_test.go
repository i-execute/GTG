package tlpack

import (
	"bytes"
	"errors"
	"github.com/i-execute/GTG/tl"
	"testing"
)

func TestBareValuesAcrossEquivalentAndIncompatibleLayers(t *testing.T) {
	const inner = "inner#a1111111 v:int = Inner;\n"
	const other = "other#a1111112 v:long = Other;\n"
	const envelope = "envelope#a1111113 item:inner = Envelope;\n"
	reg := compileText(t, inner+other+envelope)
	shifted := compileText(t, other+inner+envelope)
	ref, _ := reg.PlanByName("inner")
	good := NewObject(ref)
	good.Set("v", VInt32(42))
	build := func(target *Registry, nested *Object) (*Object, error) {
		return target.Build("envelope", map[string]Value{"item": VObject(nested)})
	}
	original, err := build(reg, good)
	if err != nil {
		t.Fatal(err)
	}
	wire, err := Encode(original)
	if err != nil {
		t.Fatal(err)
	}
	eq, err := build(shifted, good)
	if err != nil {
		t.Fatalf("unchanged bare type moved between registry indexes: %v", err)
	}
	wire2, err := Encode(eq)
	if err != nil || !bytes.Equal(wire, wire2) {
		t.Fatalf("equivalent layers: %x %v", wire2, err)
	}
	wrong, _ := shifted.PlanByName("other")
	bad := NewObject(wrong)
	bad.Set("v", VInt64(42))
	if _, err = build(reg, bad); err == nil {
		t.Fatal("different bare runtime plans at the same index accepted")
	}
	e, _ := reg.PlanByName("envelope")
	forced := NewObject(e)
	forced.Set("item", VObject(bad))
	if _, err = Encode(forced); !errors.Is(err, ErrCodec) {
		t.Fatalf("bare unchecked Set: %v", err)
	}
	if _, err = DynamicToObject(reg, tl.Dynamic{Name: "envelope", Fields: map[string]any{"item": tl.Dynamic{Name: "unrelated", Fields: map[string]any{"v": int32(42)}}}}); err == nil {
		t.Fatal("DynamicToObject discarded wrong explicit constructor")
	}
	altered := compileText(t, "inner#a1111111 v:long = Inner;\n"+envelope)
	variant, _ := altered.PlanByName("inner")
	changed := NewObject(variant)
	changed.Set("v", VInt64(42))
	if _, err = build(reg, changed); err == nil {
		t.Fatal("reused bare id with changed field shape accepted")
	}
	if _, err = reg.BuildAny("envelope", map[string]any{"item": bad}); err == nil {
		t.Fatal("BuildAny accepted unrelated bare type")
	}
}

func TestGenericQueryRejectsValueConstructors(t *testing.T) {
	r := compileText(t, "thing#a1112211 = Thing;\n---functions---\nget#a1112212 = Thing;\nwrap#a1112213 {X:Type} query:!X = X;\n")
	w, _ := r.PlanByName("wrap")
	thing, _ := r.PlanByName("thing")
	get, _ := r.PlanByName("get")
	obj := NewObject(w)
	obj.Set("query", VObject(NewObject(thing)))
	if _, err := Encode(obj); !errors.Is(err, ErrCodec) {
		t.Fatalf("!X field accepted a value: %v", err)
	}
	obj.Set("query", VObject(NewObject(get)))
	wire, err := Encode(obj)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = DecodeWith(r, wire, Limits{}); err != nil {
		t.Fatal(err)
	}
}

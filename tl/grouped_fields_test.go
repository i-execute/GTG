package tl_test

import (
	"bytes"
	"testing"

	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

func TestGroupedFieldsAgainstTDLibCompiler(t *testing.T) {
	src := "int ? = Int; long ? = Long; string ? = String;\ninputPair (x y : int) = InputPair;\ncustomTriplet (a b c:long) single:string = Triplet;\n---functions---\nthings.send (a b:InputPair) = Triplet;"
	s, err := tl.ParseSchema([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	reg, err := tlpack.Compile(s.Declarations())
	if err != nil {
		t.Fatal(err)
	}
	for name, id := range map[string]uint32{"inputPair": 0xc7ebeec0, "customTriplet": 0xb91bbef8, "things.send": 0x9d1c8523} {
		plan, ok := reg.Plan(id)
		if !ok || plan.Name != name {
			t.Fatalf("missing official constructor %s#%08x", name, id)
		}
	}
	wire, _, err := reg.EncodeAnyTo(nil, "inputPair", map[string]any{"x": 1, "y": 2})
	if err != nil || !bytes.Equal(wire, []byte{0xc0, 0xee, 0xeb, 0xc7, 1, 0, 0, 0, 2, 0, 0, 0}) {
		t.Fatalf("wire order %x: %v", wire, err)
	}
	for src, id := range map[string]uint32{"pair (a b:Vector<InputPair>) = Pair;": 0x053b23d3, "pair (a b:%InputPair) = Pair;": 0xff326677, "pair (flags flags2:#) = Pair;": 0x6bfa34c1, "pair(x y:int) = Pair;": 0xd97b1240} {
		ss, e := tl.ParseSchema([]byte("inputPair#c7ebeec0 x:int y:int = InputPair;\n" + src))
		if e != nil {
			t.Fatal(src, e)
		}
		if d, ok := ss.Constructor(id); !ok || d.Name != "pair" || len(d.Fields) != 2 {
			t.Fatalf("incorrect grouped declaration %#v", d)
		}
	}
}

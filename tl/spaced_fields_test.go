package tl_test

import (
	"bytes"
	"testing"

	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

func TestSpacedFieldTokensMatchOfficialTL(t *testing.T) {
	src := "int ? = Int; vector#1cb5c415 {t:Type} # [ t ] = Vector t;\npair a :\n int = Pair;\nopt flags : # x : flags . 0 ? int = Opt;\nnested m : Vector < Vector < int > > v : int = Nested;\nmany (a b : Vector < int >) = Many;\n---functions---\nwrap { X : Type } body : ! X = X; getMany#9a4f2867 = Vector < Vector < int > >;"
	s, err := tl.ParseSchema([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	reg, err := tlpack.Compile(s.Declarations())
	if err != nil {
		t.Fatal(err)
	}
	for name, id := range map[string]uint32{"pair": 0x608ef8f0, "opt": 0xce86eb1e, "nested": 0x6bb795f9, "many": 0x341420fd, "wrap": 0x4a73911e, "getMany": 0x9a4f2867} {
		plan, ok := reg.Plan(id)
		if !ok || plan.Name != name {
			t.Fatalf("%s#%08x missing", name, id)
		}
	}
	rt, e := s.MethodResult(tl.Dynamic{Name: "getMany"})
	if e != nil || rt != "Vector<Vector<int>>" {
		t.Fatalf("spaced return type %q: %v", rt, e)
	}
	wire, _, err := reg.EncodeAnyTo(nil, "opt", map[string]any{"x": int32(37)})
	want := []byte{0x1e, 0xeb, 0x86, 0xce, 1, 0, 0, 0, 37, 0, 0, 0}
	if err != nil || !bytes.Equal(wire, want) {
		t.Fatalf("got %x, %v", wire, err)
	}
	for _, bad := range []string{"test . thing x:int = Thing;", "thing x:test . Item = Thing;", "thing x:Vector < int = Thing;", "thing# 11111111 x:int = Thing;"} {
		if _, err := tl.ParseSchema([]byte(bad)); err == nil {
			t.Errorf("accepted malformed: %s", bad)
		}
	}
}

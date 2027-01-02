package schema

import (
	"errors"
	"testing"

	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

func TestRuntimeRejectsMismatchedLayerAndSchemaRegistry(t *testing.T) {
	parse := func(src string) *tl.Schema {
		s, e := BuildSchema([]byte(src))
		if e != nil {
			t.Fatal(e)
		}
		return s
	}
	a := parse("peer#abcd id:long = Peer;")
	b := parse("peer#abcd id:string = Peer;")
	reg, e := tlpack.Compile(b.Declarations())
	if e != nil {
		t.Fatal(e)
	}
	r := NewRuntime(ModeTrack, a, 100, true)
	for _, candidate := range []*Accepted{{Schema: a, Registry: reg, Layer: 105}, {Schema: a, Layer: 105, Report: Report{Layer: 106}}, {Schema: a, Layer: 105, Meta: DesktopMeta{Layer: 104}}, {Schema: b, Layer: -1}, {Schema: b, Layer: 0}} {
		if e := r.Adopt(candidate); !errors.Is(e, ErrValidate) {
			t.Fatalf("inconsistent pair accepted: %+v %v", candidate, e)
		}
		if got := r.Current(); got.Layer != 100 || got.Schema != a {
			t.Fatal("failed adoption changed published tuple")
		}
	}
	compatible, e := tlpack.Compile(a.Declarations())
	if e != nil {
		t.Fatal(e)
	}
	if e = r.Adopt(&Accepted{Schema: a, Registry: compatible, Layer: 101}); e != nil {
		t.Fatal(e)
	}
	if e = r.Adopt(&Accepted{Schema: b, Registry: reg, Layer: 102}); e != nil {
		t.Fatal(e)
	}
	if _, _, e = r.Registry().EncodeAnyTo(nil, "peer", map[string]any{"id": "new"}); e != nil {
		t.Fatal(e)
	}
}

func TestRuntimeKeepsIndependentButVerifiedRegistryIdentity(t *testing.T) {
	source, e := BuildSchema([]byte("point#71 x:int = Point;"))
	if e != nil {
		t.Fatal(e)
	}
	other, e := tlpack.Compile(source.Declarations())
	if e != nil {
		t.Fatal(e)
	}
	r := NewBuiltinRuntime(ModeTrack, true)
	if e = r.Adopt(&Accepted{Schema: source, Registry: other, Layer: 110}); e != nil {
		t.Fatal(e)
	}
	if got := r.Registry(); got != other {
		t.Fatal("compatible manual registry identity changed")
	}
	certified, e := tlpack.RegistryForSchema(source, nil)
	if e != nil {
		t.Fatal(e)
	}
	if check, e := tlpack.RegistryForSchema(source, certified); e != nil || check != certified {
		t.Fatal("certified schema paired incorrectly", e)
	}
}

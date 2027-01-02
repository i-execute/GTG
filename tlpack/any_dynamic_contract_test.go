package tlpack

import (
	"bytes"
	"errors"
	"testing"
)

func TestSparseNativeObjectsPreserveRequiredAndFlagGroups(t *testing.T) {
	reg := compileText(t, `sparse#aabbcc10 flags:# k:long a:flags.0?int b:flags.0?long t:flags.1?true u:flags.2?int v:flags.3?int w:flags.4?int x:flags.5?int y:flags.6?int z:flags.7?int = Sparse;
---functions---
wrap#aabbcc11 {T:Type} a:!T b:!T = Vector<T>;
fetch#aabbcc12 = long;
other#aabbcc13 = string;`)
	for _, p := range []map[string]any{{"k": "9007199254740993"}, {"k": 3, "t": false}, {"k": 4, "a": 3, "b": int64(12)}, {"k": 7, "flags": nil, "_": "sparse"}} {
		o, e := reg.BuildAny("sparse", p)
		if e != nil {
			t.Fatal(e)
		}
		wire, typ, e := reg.EncodeAnyTo(nil, "sparse", p)
		if e != nil || typ != "Sparse" {
			t.Fatal(e)
		}
		normal, e := Encode(o)
		if e != nil || !bytes.Equal(wire, normal) {
			t.Fatal(e)
		}
	}
	for _, p := range []map[string]any{{}, {"t": true}, {"k": 1, "a": 3}, {"k": 3, "t": "wrong"}, {"k": 7, "absent": nil}} {
		if _, _, e := reg.EncodeAnyTo(nil, "sparse", p); !errors.Is(e, ErrCodec) {
			t.Fatalf("invalid accepted: %v %v", p, e)
		}
	}
	f := map[string]any{"_": "fetch"}
	_, typ, e := reg.EncodeAnyTo(nil, "wrap", map[string]any{"a": f, "b": f})
	if e != nil || typ != "Vector<long>" {
		t.Fatal(typ, e)
	}
	if _, _, e = reg.EncodeAnyTo(nil, "wrap", map[string]any{"a": f, "b": map[string]any{"_": "other"}}); !errors.Is(e, ErrCodec) {
		t.Fatalf("conflicting type variables: %v", e)
	}
}

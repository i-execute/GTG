package tlpack

import (
	"bytes"
	"errors"
	"github.com/i-execute/GTG/tl"
	"testing"
)

func TestDynamicToObjectStrictCheckedWordsNestedAndBare(t *testing.T) {
	r := compileText(t, `child#7abc0101 flags:# top:flags.31?true a:flags.7?int b:flags.7?string n:int = Child;
outer#7abc0102 box:Child bare:child children:Vector<Child> = Outer;
`)
	child := func(extra map[string]any) tl.Dynamic {
		f := map[string]any{"n": int32(4)}
		for k, v := range extra {
			f[k] = v
		}
		return tl.Dynamic{Name: "child", Fields: f}
	}
	wrap := func(item tl.Dynamic, which int) tl.Dynamic {
		f := map[string]any{"box": child(nil), "bare": child(nil), "children": []any{child(nil)}}
		switch which {
		case 0:
			f["box"] = item
		case 1:
			f["bare"] = item
		case 2:
			f["children"] = []any{item}
		}
		return tl.Dynamic{Name: "outer", Fields: f}
	}
	for i := 0; i < 3; i++ {
		v := wrap(child(map[string]any{"flags": uint32(1<<31 | 1<<7), "top": true, "a": int32(2), "b": "x"}), i)
		o, e := DynamicToObjectStrict(r, v)
		if e != nil {
			t.Fatal(e)
		}
		wire, e := r.EncodeTo(nil, o)
		if e != nil {
			t.Fatal(e)
		}
		legacy, e := DynamicToObject(r, v)
		if e != nil {
			t.Fatal(e)
		}
		w2, e := r.EncodeTo(nil, legacy)
		if e != nil || !bytes.Equal(w2, wire) {
			t.Fatal(e)
		}
		for _, extra := range []map[string]any{{"future_field": "value"}, {"flags": uint32(1 << 22)}, {"flags": int32(-1)}, {"flags": "no"}, {"a": int32(2)}, {"top": nil}} {
			if _, e := DynamicToObjectStrict(r, wrap(child(extra), i)); !errors.Is(e, ErrCodec) {
				t.Fatalf("case %d with %v: %v", i, extra, e)
			}
		}
	}
}

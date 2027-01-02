package tlpack

import (
	"bytes"
	"errors"
	"testing"
)

func TestEncodeAnyVectorTransientSlabsAndValidation(t *testing.T) {
	reg := compileText(t, miniSchemaV2+`choice#aabbcc20 flags:# a:flags.1?int b:flags.1?long = Inner;
empty#aabbcc21 = Inner;
---functions---
many#aabbcc22 batch:Vector<Inner> = Vector<Inner>;`)
	valid := map[string]any{"_": "inner", "a": 7, "b": "note"}
	prepared := buildInner(t, reg, 12, "prepared")
	cases := []any{valid, map[string]any{"_": "empty"}, map[string]any{"_": "future", "x": 14}, map[string]any{"_": "choice", "a": 13, "b": int64(1) << 59}, prepared, VObject(prepared)}
	for _, n := range []int{0, 1, 2, 15, 16, 255, 256, 257, 600} {
		rows := make([]any, n)
		for i := range rows {
			rows[i] = cases[i%len(cases)]
		}
		fs := map[string]any{"batch": rows}
		obj, e := reg.BuildAny("many", fs)
		if e != nil {
			t.Fatal(e)
		}
		expected, e := Encode(obj)
		if e != nil {
			t.Fatal(e)
		}
		dst := []byte{9, 8, 7}
		actual, typ, e := reg.EncodeAnyTo(dst, "many", fs)
		if e != nil || typ != "Vector<Inner>" || !bytes.Equal(actual[:3], dst) || !bytes.Equal(actual[3:], expected) {
			t.Fatalf("vector %d mismatch: %v", n, e)
		}
	}
	for _, invalid := range []any{nil, 54, map[string]any{}, map[string]any{"_": "missing"}, map[string]any{"_": "holder", "name": "wrong"}, map[string]any{"_": "choice", "a": 3}, map[string]any{"_": "inner", "a": 3, "b": "ok", "extra": nil}, map[string]any{"_": "inner", "a": 3, "b": nil}, map[string]any{"_": "inner", "a": 1.5, "b": "ok"}} {
		dst := []byte{1, 2}
		params := map[string]any{"batch": []any{valid, valid, invalid}}
		_, buildErr := reg.BuildAny("many", params)
		wire, _, e := reg.EncodeAnyTo(dst, "many", params)
		if !errors.Is(e, ErrCodec) || !errors.Is(buildErr, ErrCodec) || wire != nil || !bytes.Equal(dst, []byte{1, 2}) {
			t.Fatalf("invalid row %T not rejected equivalently: %v %v", invalid, e, buildErr)
		}
	}
}

func TestEncodeAnyMapPathDeepCycle(t *testing.T) {
	reg := compileText(t, `branch#aabbcc72 flags:# child:flags.0?Branch = Branch;`)
	root := map[string]any{"_": "branch"}
	cur := root
	for i := 0; i < 22; i++ {
		next := map[string]any{"_": "branch"}
		cur["child"] = next
		cur = next
	}
	if _, _, e := reg.EncodeAnyTo(nil, "branch", root); e != nil {
		t.Fatalf("deep acyclic graph: %v", e)
	}
	cur["child"] = root
	if _, _, e := reg.EncodeAnyTo(nil, "branch", root); !errors.Is(e, ErrLimit) {
		t.Fatalf("deep map cycle: %v", e)
	}
}

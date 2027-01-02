package tl

import (
	"errors"
	"testing"
)

func TestStrictRecursiveNameChecksRetainLegacyMode(t *testing.T) {
	s, e := Build([]Declaration{
		{Name: "vector", Result: "Vector t", Constructor: 0x1cb5c415},
		{Name: "part", Result: "Part", Constructor: 0x50010001, Fields: []Field{{Name: "flags", Type: "#", Flag: -1}, {Name: "title", Type: "flags.1?string", Flag: 1}}},
		{Name: "nest", Result: "Nest", Constructor: 0x50010002, Fields: []Field{{Name: "parts", Type: "Vector<%Part>", Flag: -1}}},
	})
	if e != nil {
		t.Fatal(e)
	}
	f := map[string]any{"title": "🟦", "flags": int32(0)}
	v := Dynamic{Name: "nest", Fields: map[string]any{"parts": []any{Dynamic{Name: "part", Fields: f}}}}
	wire, e := s.EncodeStrict(v)
	if e != nil {
		t.Fatal(e)
	}
	n, e := s.EncodedSizeStrict(v)
	if e != nil || n != len(wire) {
		t.Fatal(n, e)
	}
	if input, u, e := s.Decode(wire); e != nil || u != nil || input.Fields["parts"].([]any)[0].(Dynamic).Fields["flags"] != int32(2) {
		t.Fatal(input, u, e)
	}
	for _, change := range []func(){func() { f["obsolete"] = true }, func() { delete(f, "obsolete"); f["flags"] = int32(1 << 15) }, func() { f["flags"] = int32(0); v.Fields["outside"] = int32(2) }} {
		change()
		if _, e := s.Encode(v); e != nil {
			t.Fatal("compat mode changed", e)
		}
		if b, e := s.EncodeStrict(v); b != nil || !errors.Is(e, ErrCodec) {
			t.Fatal(b, e)
		}
		if n, e := s.EncodedSizeStrict(v); n != 0 || !errors.Is(e, ErrCodec) {
			t.Fatal(n, e)
		}
	}
}
func BenchmarkStrictFieldEncoding(b *testing.B) {
	schema, e := Build([]Declaration{{Name: "unit", Result: "Unit", Constructor: 0x50010003, Fields: []Field{{Name: "flags", Type: "#", Flag: -1}, {Name: "label", Type: "flags.0?string", Flag: 0}, {Name: "code", Type: "int", Flag: -1}}}, {Name: "batch", Result: "Batch", Constructor: 0x50010004, Fields: []Field{{Name: "items", Type: "vector<%Unit>", Flag: -1}}}})
	if e != nil {
		b.Fatal(e)
	}
	items := make([]any, 10)
	for i := range items {
		items[i] = Dynamic{Name: "unit", Fields: map[string]any{"label": "ordinary label", "code": i}}
	}
	v := Dynamic{Name: "batch", Fields: map[string]any{"items": items}}
	for _, tc := range []struct {
		name   string
		encode func(Dynamic) ([]byte, error)
	}{{"legacy", schema.Encode}, {"strict", schema.EncodeStrict}} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, e := tc.encode(v); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}

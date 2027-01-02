package tl

import (
	"errors"
	"fmt"
	"testing"
)

func TestEncodedSizeAgreesWithEncode(t *testing.T) {
	s, err := Build([]Declaration{
		{Name: "vector", Result: "Vector t", Constructor: 0x1cb5c415},
		{Name: "node", Result: "Node", Constructor: 0x50300001, Fields: []Field{{Name: "val", Type: "int", Flag: -1}}},
		{Name: "payload", Result: "Payload", Constructor: 0x50300002, Fields: []Field{{Name: "flags", Type: "#", Flag: -1}, {Name: "label", Type: "flags.1?string", Flag: 1}, {Name: "rate", Type: "flags.1?double", Flag: 1}, {Name: "items", Type: "vector<%Node>", Flag: -1}, {Name: "data", Type: "bytes", Flag: -1}, {Name: "key", Type: "int128", Flag: -1}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{0, 1, 2, 3, 4, 252, 253, 254, 255, 256, 1024, 4097} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			value := Dynamic{Name: "payload", Fields: map[string]any{"label": "👾", "rate": 1.5, "items": []any{Dynamic{Name: "node", Fields: map[string]any{"val": -3}}}, "data": make([]byte, n), "key": make([]byte, 16)}}
			size, e := s.EncodedSize(value)
			wire, e2 := s.Encode(value)
			if e != nil || e2 != nil || size != len(wire) {
				t.Fatal(n, size, len(wire), e, e2)
			}
			for _, bad := range []func(){func() { delete(value.Fields, "label") }, func() { delete(value.Fields, "rate"); value.Fields["key"] = []byte{1} }, func() { value.Fields["key"] = make([]byte, 16); value.Fields["items"] = []any{Dynamic{Name: "bad"}} }} {
				bad()
				size, e = s.EncodedSize(value)
				wire, e2 = s.Encode(value)
				if !errors.Is(e, ErrCodec) || !errors.Is(e2, ErrCodec) || size != 0 || wire != nil {
					t.Fatal(size, e, e2)
				}
			}
		})
	}
	var absent *Schema
	if n, e := absent.EncodedSize(Dynamic{}); n != 0 || !errors.Is(e, ErrCodec) {
		t.Fatal(n, e)
	}
}
func TestEncodedSizePreservesLengthLimits(t *testing.T) {
	s, e := Build([]Declaration{{Name: "many", Result: "Many", Constructor: 0x50300003, Fields: []Field{{Name: "data", Type: "vector<bytes>", Flag: -1}}}})
	if e != nil {
		t.Fatal(e)
	}
	chunk := make([]byte, 1<<20)
	parts := make([]any, 32)
	for i := range parts {
		parts[i] = chunk
	}
	for _, vs := range [][]any{parts, {make([]byte, 1<<24)}} {
		v := Dynamic{Name: "many", Fields: map[string]any{"data": vs}}
		n, e := s.EncodedSize(v)
		if n != 0 || !errors.Is(e, ErrLimit) {
			t.Fatal(n, e)
		}
	}
}

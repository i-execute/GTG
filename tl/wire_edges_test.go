package tl_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"

	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

func TestWireFramingAndBorrowedFieldBounds(t *testing.T) {
	decls := []tl.Declaration{
		{Name: "scalarPair", Constructor: 40, Result: "Pair", Fields: []tl.Field{{Name: "left", Type: "bytes", Flag: -1}, {Name: "right", Type: "int128", Flag: -1}, {Name: "tail", Type: "int", Flag: -1}}},
		{Name: "item", Constructor: 41, Result: "Item"},
		{Name: "group", Constructor: 42, Result: "Group", Fields: []tl.Field{{Name: "item", Type: "Item", Flag: -1}, {Name: "tail", Type: "int", Flag: -1}}},
		{Name: "vector", Constructor: 0x1cb5c415, Result: "Vector t"},
		{Name: "flagsValue", Constructor: 43, Result: "FlagsValue", Fields: []tl.Field{{Name: "flags", Type: "#", Flag: -1}, {Name: "enabled", Type: "flags.1?true", Flag: 1}}},
	}
	s, err := tl.Build(decls)
	if err != nil {
		t.Fatal(err)
	}
	reg, err := tlpack.Compile(decls)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("borrowed append", func(t *testing.T) {
		raw, err := s.Encode(tl.Dynamic{Name: "scalarPair", Fields: map[string]any{"left": []byte("abc"), "right": make([]byte, 16), "tail": int32(21)}})
		if err != nil {
			t.Fatal(err)
		}
		copyWire := bytes.Clone(raw)
		d, u, e := s.DecodeZeroCopy(raw)
		if e != nil || u != nil {
			t.Fatal(e, u)
		}
		for _, name := range []string{"left", "right"} {
			b := d.Fields[name].([]byte)
			if cap(b) != len(b) {
				t.Errorf("%s exposes sibling capacity=%d len=%d", name, cap(b), len(b))
			}
			_ = append(b, 0x88)
		}
		if !bytes.Equal(copyWire, raw) {
			t.Fatal("append overwrote next field")
		}
	})
	t.Run("nested unknown is not a delimited value", func(t *testing.T) {
		raw := make([]byte, 12)
		binary.LittleEndian.PutUint32(raw, 42)
		binary.LittleEndian.PutUint32(raw[4:], 999)
		binary.LittleEndian.PutUint32(raw[8:], 77)
		if _, _, err := s.Decode(raw); !errors.Is(err, tl.ErrCodec) {
			t.Fatalf("map returned a decoded tail from an unknown object: %v", err)
		}
		if _, _, err := tlpack.DecodeWith(reg, raw, tlpack.Limits{}); err == nil {
			t.Fatal("compiled returned a decoded tail for unknown object")
		}
		if _, u, e := s.Decode(raw[4:]); e != nil || u == nil || !bytes.Equal(u.Data, raw[4:]) {
			t.Fatal("root unknown was not preserved")
		}
	})
	t.Run("flags true is boolean", func(t *testing.T) {
		for _, v := range []any{"false", int(1)} {
			if _, e := s.Encode(tl.Dynamic{Name: "flagsValue", Fields: map[string]any{"enabled": v}}); !errors.Is(e, tl.ErrCodec) {
				t.Fatalf("invalid value %T was accepted", v)
			}
		}
		for _, v := range []bool{false, true} {
			out, e := s.Encode(tl.Dynamic{Name: "flagsValue", Fields: map[string]any{"enabled": v}})
			if e != nil || (binary.LittleEndian.Uint32(out[4:]) != 0) != v {
				t.Fatal(v, e)
			}
		}
	})
	t.Run("zero width vector elements", func(t *testing.T) {
		raw := make([]byte, 8)
		binary.LittleEndian.PutUint32(raw, 0x1cb5c415)
		binary.LittleEndian.PutUint32(raw[4:], 3)
		v, _, e := s.DecodeExpect(raw, "Vector<true>")
		if e != nil {
			t.Fatal(e)
		}
		for _, it := range v.([]any) {
			if it != true {
				t.Fatal(it)
			}
		}
		cp, _, e := tlpack.DecodeResult(reg, raw, tlpack.Limits{}, "Vector<true>")
		items, ok := cp.List()
		if e != nil || !ok || len(items) != 3 {
			t.Fatal(e, items)
		}
	})
}

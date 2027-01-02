package tl_test

import (
	"encoding/binary"
	"testing"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func TestDecodeExpectRootVector(t *testing.T) {
	s := schema.Builtin()
	longs := make([]byte, 16)
	binary.LittleEndian.PutUint32(longs[0:], 0x1cb5c415)
	binary.LittleEndian.PutUint32(longs[4:], 1)
	binary.LittleEndian.PutUint64(longs[8:], 42)
	value, unknown, err := s.DecodeExpect(longs, "Vector<long>")
	if err != nil || unknown != nil {
		t.Fatalf("long vector decode failed: %v %v", err, unknown)
	}
	items, ok := value.([]any)
	if !ok || len(items) != 1 || items[0].(int64) != 42 {
		t.Fatalf("long vector value rejected: %#v", value)
	}
	boxed := make([]byte, 12)
	binary.LittleEndian.PutUint32(boxed[0:], 0x1cb5c415)
	binary.LittleEndian.PutUint32(boxed[4:], 1)
	binary.LittleEndian.PutUint32(boxed[8:], 0x997275b5)
	value, unknown, err = s.DecodeExpect(boxed, "Vector<Bool>")
	if err != nil || unknown != nil {
		t.Fatalf("boxed vector decode failed: %v %v", err, unknown)
	}
	items, ok = value.([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("boxed vector value rejected: %#v", value)
	}
	element, ok := items[0].(tl.Dynamic)
	if !ok || element.Name != "boolTrue" {
		t.Fatalf("boxed element rejected: %#v", items[0])
	}
	trailing := append([]byte(nil), boxed...)
	trailing = append(trailing, 0)
	if _, _, err := s.DecodeExpect(trailing, "Vector<Bool>"); err == nil {
		t.Fatal("trailing bytes accepted")
	}
	if _, _, err := s.DecodeExpect(boxed[:8], "Vector<Bool>"); err == nil {
		t.Fatal("truncated vector accepted")
	}
}

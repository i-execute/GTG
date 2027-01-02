package tl_test

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

func TestFutureSaltsBareWireAgainstIndependentLayout(t *testing.T) {
	// Official service layout: no vector constructor and no future_salt tag.
	wire := binary.LittleEndian.AppendUint32(nil, 0xae500895)
	wire = binary.LittleEndian.AppendUint64(wire, 9007199254740993)
	for _, word := range []uint32{12, 1, 10, 20} {
		wire = binary.LittleEndian.AppendUint32(wire, word)
	}
	wire = binary.LittleEndian.AppendUint64(wire, 9007199254740995)
	s := schema.Builtin()
	value := tl.Dynamic{Name: "future_salts", Fields: map[string]any{"req_msg_id": int64(9007199254740993), "now": int32(12), "salts": []any{tl.Dynamic{Name: "future_salt", Fields: map[string]any{"valid_since": int32(10), "valid_until": int32(20), "salt": int64(9007199254740995)}}}}}
	encoded, err := s.Encode(value)
	if err != nil || !bytes.Equal(encoded, wire) {
		t.Fatal("legacy service layout differs", err)
	}
	decoded, unknown, err := s.Decode(wire)
	if err != nil || unknown != nil {
		t.Fatal("legacy service decode", err)
	}
	item := decoded.Fields["salts"].([]any)[0].(tl.Dynamic)
	if item.Fields["salt"] != int64(9007199254740995) {
		t.Fatal("salt precision")
	}
	reg := schema.BuiltinRegistry()
	obj, unknownObject, err := tlpack.DecodeWith(reg, wire, tlpack.Limits{})
	if err != nil || unknownObject != nil {
		t.Fatal("object service decode", err)
	}
	encoded, err = tlpack.Encode(obj)
	if err != nil || !bytes.Equal(encoded, wire) {
		t.Fatal("object service layout differs", err)
	}
	for _, expr := range []string{"future_salt", "%FutureSalt"} {
		bare, unknown, err := s.DecodeExpect(wire[20:], expr)
		if err != nil || unknown != nil || bare.(tl.Dynamic).Fields["salt"] != int64(9007199254740995) {
			t.Fatal("bare root", expr, err)
		}
	}
	if _, _, err := s.DecodeExpect(append(wire[20:], 0), "future_salt"); err == nil {
		t.Fatal("bare trailing bytes accepted")
	}
}

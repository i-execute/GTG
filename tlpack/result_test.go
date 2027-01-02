package tlpack

import (
	"testing"
)

func TestDecodeResult(t *testing.T) {
	reg := compileText(t, miniSchemaV2)
	plan, _ := reg.PlanByName("inner")
	obj := NewObject(plan)
	obj.Set("a", VInt32(1))
	obj.Set("b", VString("x"))
	wire, err := Encode(obj)
	if err != nil {
		t.Fatal(err)
	}
	value, unknown, err := DecodeResult(reg, wire, Limits{}, "Inner")
	if err != nil || unknown != nil {
		t.Fatalf("plain: %v %v", err, unknown)
	}
	if nested, ok := value.Object(); !ok || nested.Plan().Name != "inner" {
		t.Fatalf("plain value: %v", value)
	}
	vectorWire := append([]byte{0x15, 0xc4, 0xb5, 0x1c, 0x02, 0x00, 0x00, 0x00}, wire...)
	vectorWire = append(vectorWire, wire...)
	value, unknown, err = DecodeResult(reg, vectorWire, Limits{}, "Vector<Inner>")
	if err != nil || unknown != nil {
		t.Fatalf("vector: %v %v", err, unknown)
	}
	list, ok := value.List()
	if !ok || len(list) != 2 {
		t.Fatalf("vector value: %v", value)
	}
	if _, unknown, err = DecodeResult(reg, vectorWire, Limits{}, "Inner"); err != nil || unknown == nil {
		t.Fatalf("mismatched shape: %v %v", err, unknown)
	}
	unknownWire := []byte{0xef, 0xbe, 0xad, 0xde, 1, 2, 3, 4}
	_, unknown, err = DecodeResult(reg, unknownWire, Limits{}, "Inner")
	if err != nil || unknown == nil || unknown.ID != 0xdeadbeef {
		t.Fatalf("unknown: %v %v", err, unknown)
	}
}

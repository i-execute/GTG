package tlpack

import (
	"encoding/binary"
	"math"
	"reflect"
	"testing"
)

func TestScalarResultPrecisionAndLimits(t *testing.T) {
	reg := compileText(t, miniSchemaV2)
	for _, test := range []struct {
		expr string
		wire []byte
		want Value
	}{
		{"int", []byte{255, 255, 255, 255}, VInt32(-1)},
		{"long", binary.LittleEndian.AppendUint64(nil, 9007199254740993), VInt64(9007199254740993)},
		{"double", binary.LittleEndian.AppendUint64(nil, math.Float64bits(1.25)), VFloat64(1.25)},
		{"string", []byte{2, 'o', 'k', 0}, VString("ok")},
		{"bytes", []byte{2, 0, 255, 0}, VBytes([]byte{0, 255})},
		{"int128", make([]byte, 16), VInt128([16]byte{})},
		{"int256", make([]byte, 32), VInt256([32]byte{})},
	} {
		t.Run(test.expr, func(t *testing.T) {
			value, unknown, err := DecodeResult(reg, test.wire, Limits{}, test.expr)
			got, gotOK := ValueToAny(value)
			want, wantOK := ValueToAny(test.want)
			if err != nil || unknown != nil || value.Kind() != test.want.Kind() || !gotOK || !wantOK || !reflect.DeepEqual(got, want) {
				t.Fatal("scalar decode mismatch", value, err)
			}
			if _, _, err := DecodeResult(reg, test.wire[:len(test.wire)-1], Limits{}, test.expr); err == nil {
				t.Fatal("truncated scalar accepted")
			}
			if _, _, err := DecodeResult(reg, append(append([]byte(nil), test.wire...), 0), Limits{}, test.expr); err == nil {
				t.Fatal("trailing bytes accepted")
			}
		})
	}
	wire := binary.LittleEndian.AppendUint32(nil, 1)
	wire = binary.LittleEndian.AppendUint64(wire, math.MaxUint64)
	value, _, err := DecodeResult(reg, wire, Limits{}, "vector<long>")
	list, ok := value.List()
	if err != nil || !ok || len(list) != 1 {
		t.Fatal("bare vector", err)
	}
	if n, _ := list[0].Int64(); n != -1 {
		t.Fatal("signed long changed", n)
	}
}

func TestDoublePreservesBits(t *testing.T) {
	r := compileText(t, "scalar#aabbcc20 d:double = Scalar;\n")
	plan, _ := r.PlanByName("scalar")
	o := NewObject(plan)
	for _, word := range []uint64{0, 1 << 63, 1, 0x7ff0000000000000, 0x7ff8000000000123, 0xfff0000000000001} {
		o.Set("d", VFloat64(math.Float64frombits(word)).Copy())
		wire, err := Encode(o)
		if err != nil || len(wire) != 12 || binary.LittleEndian.Uint64(wire[4:]) != word {
			t.Fatalf("encode %016x: %x %v", word, wire, err)
		}
		v, _, err := DecodeResult(r, wire[4:], Limits{}, "double")
		x, ok := v.Float64()
		if err != nil || !ok || math.Float64bits(x) != word {
			t.Fatalf("decode %016x: %016x %v", word, math.Float64bits(x), err)
		}
	}
}

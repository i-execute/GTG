package tlpack

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/i-execute/GTG/internal/tlparse"
	"github.com/i-execute/GTG/tl"
)

func objectFromJSON(reg *Registry, plan *Plan, raw map[string]any) (*Object, bool) {
	fields, ok := raw["f"].(map[string]any)
	if !ok {
		return nil, false
	}
	obj := NewObject(plan)
	for ord := range plan.ops {
		item := &plan.ops[ord]
		entry, present := fields[item.name]
		if !present {
			continue
		}
		value, ok := valueFromJSON(reg, item, entry)
		if !ok {
			return nil, false
		}
		obj.values[ord] = value
	}
	return obj, true
}

func valueFromJSON(reg *Registry, item *op, raw any) (Value, bool) {
	data, ok := raw.(map[string]any)
	if !ok {
		return Value{}, false
	}
	switch item.kind {
	case opInt32:
		number, ok := data["i32"].(float64)
		if !ok {
			return Value{}, false
		}
		return VInt32(int32(number)), true
	case opInt64:
		text, ok := data["i64"].(string)
		if !ok {
			return Value{}, false
		}
		number, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return Value{}, false
		}
		return VInt64(number), true
	case opDouble:
		number, ok := data["f64"].(float64)
		if !ok {
			return Value{}, false
		}
		return VFloat64(number), true
	case opString:
		text, ok := data["str"].(string)
		if !ok {
			return Value{}, false
		}
		return VString(text), true
	case opBytes:
		text, ok := data["bin"].(string)
		if !ok {
			return Value{}, false
		}
		raw, err := hex.DecodeString(text)
		if err != nil {
			return Value{}, false
		}
		return VBytes(raw), true
	case opInt128, opInt256:
		text, ok := data["bin"].(string)
		if !ok {
			return Value{}, false
		}
		raw, err := hex.DecodeString(text)
		if err != nil {
			return Value{}, false
		}
		if item.kind == opInt128 && len(raw) != 16 {
			return Value{}, false
		}
		if item.kind == opInt256 && len(raw) != 32 {
			return Value{}, false
		}
		var fixed [32]byte
		copy(fixed[:], raw)
		if item.kind == opInt128 {
			var small [16]byte
			copy(small[:], raw)
			return VInt128(small), true
		}
		return VInt256(fixed), true
	case opTrue:
		return VTrue(), true
	case opBoxed:
		name, _ := data["o"].(string)
		plan, ok := reg.PlanByName(name)
		if !ok {
			return Value{}, false
		}
		obj, ok := objectFromJSON(reg, plan, data)
		if !ok {
			return Value{}, false
		}
		return VObject(obj), true
	case opBare:
		plan := reg.plans[item.planIdx]
		obj, ok := objectFromJSON(reg, plan, data)
		if !ok {
			return Value{}, false
		}
		return VObject(obj), true
	case opVector, opBareVector:
		list, ok := data["l"].([]any)
		if !ok {
			return Value{}, false
		}
		values := make([]Value, 0, len(list))
		for _, inner := range list {
			value, ok := valueFromJSON(reg, item.item, inner)
			if !ok {
				return Value{}, false
			}
			values = append(values, value)
		}
		return VList(values), true
	}
	return Value{}, false
}

func TestDifferentialOracle(t *testing.T) {
	path := os.Getenv("GTG_ORACLE_GOLDEN")
	if path == "" {
		t.Skip("GTG_ORACLE_GOLDEN not set")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var decls []tl.Declaration
	var mt string
	for _, file := range []string{"../schema/builtin_api.tl", "../schema/builtin_mtproto.tl", "../schema/builtin_wire.tl"} {
		src, readErr := os.ReadFile(file)
		if readErr != nil {
			t.Fatal(readErr)
		}
		parsed, parseErr := tlparse.Parse(src)
		if parseErr != nil {
			t.Fatal(parseErr)
		}
		if strings.HasSuffix(file, "builtin_wire.tl") {
			decls, err = tlparse.MergeWire(decls, parsed, mt)
			if err != nil {
				t.Fatal(err)
			}
		} else {
			if strings.HasSuffix(file, "builtin_mtproto.tl") {
				mt = string(src)
			}
			decls = append(decls, parsed...)
		}
	}
	reg, err := Compile(decls)
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for lineNumber, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var entry struct {
			Name  string         `json:"name"`
			Ctor  uint32         `json:"ctor"`
			Wire  string         `json:"wire"`
			Value map[string]any `json:"value"`
		}
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("line %d: %v", lineNumber+1, err)
		}
		plan, ok := reg.PlanByName(entry.Name)
		if !ok {
			t.Fatalf("line %d %s: plan missing", lineNumber+1, entry.Name)
		}
		obj, ok := objectFromJSON(reg, plan, map[string]any{"f": entry.Value["f"]})
		if !ok {
			t.Fatalf("line %d %s: rebuild failed", lineNumber+1, entry.Name)
		}
		wire, err := Encode(obj)
		if err != nil {
			t.Fatalf("line %d %s: encode: %v", lineNumber+1, entry.Name, err)
		}
		if hex.EncodeToString(wire) != entry.Wire {
			t.Fatalf("line %d %s: wire mismatch\nours: %s\ngold: %s", lineNumber+1, entry.Name, hex.EncodeToString(wire), entry.Wire)
		}
		decoded, unknown, err := DecodeWith(reg, wire, Limits{})
		if err != nil || unknown != nil {
			t.Fatalf("line %d %s: decode: %v %v", lineNumber+1, entry.Name, err, unknown)
		}
		again, err := Encode(decoded)
		if err != nil || hex.EncodeToString(again) != entry.Wire {
			t.Fatalf("line %d %s: round-trip mismatch", lineNumber+1, entry.Name)
		}
		checked++
	}
	if checked < 1000 {
		t.Fatalf("too few golden entries: %d", checked)
	}
	t.Logf("differential entries checked: %d", checked)
}

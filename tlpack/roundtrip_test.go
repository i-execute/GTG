package tlpack

import (
	"bytes"
	"math/rand/v2"
	"os"
	"strings"
	"testing"

	"github.com/i-execute/GTG/internal/tlparse"
	"github.com/i-execute/GTG/tl"
)

type gen struct {
	rng          *rand.Rand
	reg          *Registry
	leaves       map[int32]bool
	byUnion      map[string][]int32
	queryMethods []int32
	budget       int
	grounds      map[string]int
}

func (g *gen) note(reason string) {
	if g.grounds == nil {
		g.grounds = map[string]int{}
	}
	g.grounds[reason]++
}

func (g *gen) take() bool {
	if g.budget <= 0 {
		return false
	}
	g.budget--
	return true
}

func leafPlan(plan *Plan) bool {
	for index := range plan.ops {
		item := &plan.ops[index]
		if item.kind == opBoxed || item.kind == opBare {
			return false
		}
		if item.item != nil && (item.item.kind == opBoxed || item.item.kind == opBare) {
			return false
		}
	}
	return true
}

func (g *gen) candidates(typeExpr string, deep bool) ([]int32, bool) {
	list := g.byUnion[typeExpr]
	if len(list) == 0 && strings.HasPrefix(typeExpr, "!") {
		list = g.queryMethods
	}
	if len(list) == 0 {
		return nil, false
	}
	if !deep {
		return list, true
	}
	filtered := make([]int32, 0, len(list))
	for _, index := range list {
		if g.leaves[index] {
			filtered = append(filtered, index)
		}
	}
	if len(filtered) == 0 {
		return nil, false
	}
	return filtered, true
}

func (g *gen) object(plan *Plan, depth int) (*Object, bool) {
	if !g.take() {
		g.note("budget")
		return nil, false
	}
	obj := NewObject(plan)
	// Group by schema metadata independently of the encoder's linked lists.
	groups := make(map[int][]int)
	for i, op := range plan.ops {
		if op.slot >= 0 {
			key := op.slot<<8 | int(op.bit)
			groups[key] = append(groups[key], i)
		}
	}
	for _, members := range groups {
		if g.rng.IntN(100) >= 55 {
			continue
		}
		values := make([]Value, 0, len(members))
		ok := true
		for _, ord := range members {
			value, built := g.value(&plan.ops[ord], depth)
			if !built {
				ok = false
				break
			}
			values = append(values, value)
		}
		if !ok {
			continue
		}
		for index, ord := range members {
			obj.values[ord] = values[index]
		}
	}
	for ord := range plan.ops {
		item := &plan.ops[ord]
		if item.slot >= 0 || item.kind == opFlags || item.kind == opTrue {
			continue
		}
		value, built := g.value(item, depth)
		if !built {
			g.note("required:" + item.name)
			return nil, false
		}
		obj.values[ord] = value
	}
	return obj, true
}

func (g *gen) value(item *op, depth int) (Value, bool) {
	if !g.take() {
		g.note("budget")
		return Value{}, false
	}
	deep := depth >= 8
	switch item.kind {
	case opInt32:
		return VInt32(g.rng.Int32()), true
	case opInt64:
		return VInt64(g.rng.Int64()), true
	case opDouble:
		return VFloat64(g.rng.Float64()*1e9 - 5e8), true
	case opString:
		raw := make([]byte, g.rng.IntN(13))
		for index := range raw {
			raw[index] = byte('a' + g.rng.IntN(26))
		}
		return VString(string(raw)), true
	case opBytes:
		raw := make([]byte, g.rng.IntN(49))
		for index := range raw {
			raw[index] = byte(g.rng.IntN(256))
		}
		return VBytes(raw), true
	case opInt128:
		var raw [16]byte
		for index := range raw {
			raw[index] = byte(g.rng.IntN(256))
		}
		return VInt128(raw), true
	case opInt256:
		var raw [32]byte
		for index := range raw {
			raw[index] = byte(g.rng.IntN(256))
		}
		return VInt256(raw), true
	case opTrue:
		return VTrue(), true
	case opBare:
		obj, ok := g.object(g.reg.plans[item.planIdx], depth+1)
		if !ok {
			return Value{}, false
		}
		return VObject(obj), true
	case opBoxed:
		list, ok := g.candidates(item.typeExpr, deep)
		if !ok {
			g.note("union:" + item.typeExpr)
			return Value{}, false
		}
		plan := g.reg.plans[list[g.rng.IntN(len(list))]]
		obj, ok := g.object(plan, depth+1)
		if !ok {
			return Value{}, false
		}
		return VObject(obj), true
	case opVector, opBareVector:
		count := g.rng.IntN(5)
		list := make([]Value, 0, count)
		for index := 0; index < count; index++ {
			value, ok := g.value(item.item, depth+1)
			if !ok {
				return Value{}, false
			}
			list = append(list, value)
		}
		return VList(list), true
	}
	g.note("kind")
	return Value{}, false
}

func loadRegistry(t testing.TB, paths ...string) *Registry {
	t.Helper()
	seenCtor := map[uint32]bool{}
	seenName := map[string]bool{}
	decls := make([]tl.Declaration, 0, 4096)
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := tlparse.Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range parsed {
			if seenCtor[decl.Constructor] || seenName[decl.Name] {
				continue
			}
			seenCtor[decl.Constructor] = true
			seenName[decl.Name] = true
			decls = append(decls, decl)
		}
	}
	reg, err := Compile(decls)
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

func newGen(reg *Registry) *gen {
	g := &gen{
		rng:     rand.New(rand.NewChaCha8([32]byte{7, 7, 7})),
		reg:     reg,
		leaves:  make(map[int32]bool, len(reg.plans)),
		byUnion: map[string][]int32{},
		budget:  400000,
		grounds: map[string]int{},
	}
	for index, plan := range reg.plans {
		g.leaves[int32(index)] = leafPlan(plan)
		if plan.Function {
			g.queryMethods = append(g.queryMethods, int32(index))
		} else {
			g.byUnion[plan.Result] = append(g.byUnion[plan.Result], int32(index))
		}
	}
	return g
}

func TestRoundTripAllDeclarations(t *testing.T) {
	reg := loadRegistry(t, "../schema/testdata/desktop_api_layer237.tl", "../schema/testdata/desktop_mtproto.tl")
	g := newGen(reg)
	rounds := 0
	for _, plan := range reg.plans {
		obj, ok := g.object(plan, 0)
		if !ok {
			continue
		}
		wire, err := Encode(obj)
		if err != nil {
			t.Fatalf("%s: encode: %v", plan.Name, err)
		}
		decoded, unknown, err := DecodeWith(reg, wire, Limits{})
		if err != nil {
			t.Fatalf("%s: decode: %v", plan.Name, err)
		}
		if unknown != nil {
			t.Fatalf("%s: unexpected unknown %08x", plan.Name, unknown.ID)
		}
		again, err := Encode(decoded)
		if err != nil {
			t.Fatalf("%s: re-encode: %v", plan.Name, err)
		}
		if !bytes.Equal(wire, again) {
			t.Fatalf("%s: re-encode mismatch\n%x\n%x", plan.Name, wire, again)
		}
		rounds++
	}
	if rounds < 1500 {
		t.Fatalf("round-trips too few: %d", rounds)
	}
	t.Logf("round-trips=%d decls=%d", rounds, len(reg.plans))
	for reason, count := range g.grounds {
		t.Logf("skip %s: %d", reason, count)
	}
}

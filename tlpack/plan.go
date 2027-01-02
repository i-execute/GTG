package tlpack

import (
	"strconv"
	"strings"

	"github.com/i-execute/GTG/tl"
)

type opKind uint8

const (
	opFlags opKind = iota
	opInt32
	opInt64
	opDouble
	opString
	opBytes
	opInt128
	opInt256
	opTrue
	opBoxed
	opBare
	opVector
	opBareVector
)

type op struct {
	name           string
	typeExpr       string
	item           *op
	barePlan       *Plan
	slot           int
	flagNext       int // Next optional field controlled by this word; zero ends the chain.
	planIdx        int32
	kind           opKind
	bit            uint8
	acceptAnyBoxed bool
}

type Plan struct {
	Name           string
	Constructor    uint32
	Result         string
	Function       bool
	index          int32
	longPair       bool
	resultBindings []int
	singleFlagOrd  int8    // >= 0 when plan has <=64 ops and exactly 1 opFlags word
	optionalMask   uint64  // bitmask of ops with slot >= 0 (when len(ops) <= 64)
	zeroFlagOps    []uint8 // ordered required ops (slot < 0) when singleFlagOrd >= 0
	zeroFlagStart  uint8
	ops            []op
	names          map[string]int
}

func (p *Plan) Len() int { return len(p.ops) }

func (p *Plan) FieldIndex(name string) (int, bool) {
	if p.names != nil {
		index, ok := p.names[name]
		return index, ok
	}
	for i := range p.ops {
		if p.ops[i].name == name {
			return i, true
		}
	}
	return 0, false
}

type compileScratch struct {
	flagOrders []uint8
	vectors    map[string]op
}

func (s *compileScratch) fieldType(r *Registry, expr string) (op, error) {
	if len(expr) > 7 && (expr[0] == 'v' || expr[0] == 'V') && strings.HasPrefix(expr[1:], "ector<") {
		if item, ok := s.vectors[expr]; ok {
			return item, nil
		}
		item, err := parseTypeOp(r, expr)
		if err != nil {
			return op{}, err
		}
		if s.vectors == nil {
			s.vectors = make(map[string]op)
		}
		s.vectors[expr] = item
		return item, nil
	}
	return parseTypeOp(r, expr)
}

func compileFields(reg *Registry, plan *Plan, fields []tl.Field, opSlab []op, scratch *compileScratch) ([]op, error) {
	plan.singleFlagOrd = -1
	if len(fields) > 0 {
		// Small constructors need only a few string comparisons.
		if len(fields) > 8 {
			plan.names = make(map[string]int, len(fields))
		}
		if len(opSlab) >= len(fields) {
			plan.ops = opSlab[:0:len(fields)]
			opSlab = opSlab[len(fields):]
		} else {
			plan.ops = make([]op, 0, len(fields))
		}
	}
	flagOrds := make(map[string]int, 2)
	flagCount := 0
	lastFlagOrd := -1
	for _, field := range fields {
		if _, duplicate := plan.FieldIndex(field.Name); duplicate || field.Name == "" || field.Flag < -1 || field.Flag > 31 {
			return opSlab, ErrSchema
		}
		if field.Type == "#" {
			if field.Flag != -1 {
				return opSlab, ErrSchema
			}
			ord := len(plan.ops)
			plan.ops = append(plan.ops, op{kind: opFlags, name: field.Name, slot: -1})
			if plan.names != nil {
				plan.names[field.Name] = ord
			}
			flagOrds[field.Name] = ord
			flagCount++
			lastFlagOrd = ord
			continue
		}
		next := op{name: field.Name}
		typeExpr := field.Type
		if field.Flag >= 0 {
			offset := strings.IndexByte(typeExpr, '?')
			if offset <= 0 {
				return opSlab, ErrSchema
			}
			prefix := typeExpr[:offset]
			dot := strings.IndexByte(prefix, '.')
			if dot <= 0 {
				return opSlab, ErrSchema
			}
			slot, ok := flagOrds[prefix[:dot]]
			if !ok {
				return opSlab, ErrSchema
			}
			bit, err := strconv.Atoi(prefix[dot+1:])
			if err != nil || bit != field.Flag {
				return opSlab, ErrSchema
			}
			next.slot = slot
			next.bit = uint8(field.Flag)
			typeExpr = typeExpr[offset+1:]
		} else {
			if strings.ContainsRune(typeExpr, '?') {
				return opSlab, ErrSchema
			}
			next.slot = -1
		}
		built, err := scratch.fieldType(reg, typeExpr)
		if err != nil {
			return opSlab, err
		}
		next.kind = built.kind
		next.item = built.item
		next.planIdx = built.planIdx
		next.barePlan = built.barePlan
		next.typeExpr = built.typeExpr
		next.acceptAnyBoxed = built.acceptAnyBoxed
		ord := len(plan.ops)
		if plan.Function && strings.HasPrefix(next.typeExpr, "!") && tl.BindResult(plan.Result, next.typeExpr[1:], "*") != plan.Result {
			plan.resultBindings = append(plan.resultBindings, ord)
		}
		if next.slot >= 0 {
			next.flagNext = plan.ops[next.slot].flagNext
			plan.ops[next.slot].flagNext = ord
		}
		plan.ops = append(plan.ops, next)
		if plan.names != nil {
			plan.names[field.Name] = ord
		}
	}
	plan.longPair = len(plan.ops) == 2 && plan.ops[0].kind == opInt64 && plan.ops[1].kind == opInt64
	if flagCount == 1 && len(plan.ops) <= 64 {
		plan.singleFlagOrd = int8(lastFlagOrd)
		var optMask uint64
		req := scratch.flagOrders[:0:len(plan.ops)]
		var afterIdx int
		for ord := range plan.ops {
			if plan.ops[ord].slot >= 0 {
				optMask |= 1 << uint(ord)
			} else {
				req = append(req, uint8(ord))
				if ord == lastFlagOrd {
					afterIdx = len(req)
				}
			}
		}
		if optMask != 0 {
			plan.optionalMask = optMask
			plan.zeroFlagOps = req[:len(req):len(req)]
			scratch.flagOrders = scratch.flagOrders[len(req):]
			plan.zeroFlagStart = uint8(afterIdx)
		} else {
			plan.singleFlagOrd = -1
		}
	}
	return opSlab, nil
}

func parseTypeOp(reg *Registry, typeExpr string) (op, error) {
	built, err := parseTypeCore(reg, typeExpr)
	if err != nil {
		return op{}, err
	}
	built.typeExpr = typeExpr
	built.acceptAnyBoxed = strings.HasPrefix(typeExpr, "!") || typeExpr == "Object" || typeExpr == "X"
	return built, nil
}

func parseTypeCore(reg *Registry, typeExpr string) (op, error) {
	generic := strings.HasPrefix(typeExpr, "!")
	typeExpr = strings.TrimPrefix(typeExpr, "!")
	if strings.HasPrefix(typeExpr, "Vector<") && strings.HasSuffix(typeExpr, ">") {
		item, err := parseTypeOp(reg, typeExpr[7:len(typeExpr)-1])
		if err != nil {
			return op{}, err
		}
		return op{kind: opVector, item: &item, slot: -1}, nil
	}
	if strings.HasPrefix(typeExpr, "vector<") && strings.HasSuffix(typeExpr, ">") {
		item, err := parseTypeOp(reg, typeExpr[7:len(typeExpr)-1])
		if err != nil {
			return op{}, err
		}
		return op{kind: opBareVector, item: &item, slot: -1}, nil
	}
	switch typeExpr {
	case "int":
		return op{kind: opInt32, slot: -1}, nil
	case "long":
		return op{kind: opInt64, slot: -1}, nil
	case "double":
		return op{kind: opDouble, slot: -1}, nil
	case "string":
		return op{kind: opString, slot: -1}, nil
	case "bytes":
		return op{kind: opBytes, slot: -1}, nil
	case "int128":
		return op{kind: opInt128, slot: -1}, nil
	case "int256":
		return op{kind: opInt256, slot: -1}, nil
	case "true":
		return op{kind: opTrue, slot: -1}, nil
	}
	name := strings.TrimPrefix(typeExpr, "%")
	bare := name != typeExpr
	if !bare && !generic {
		last := name
		if dot := strings.LastIndexByte(name, '.'); dot >= 0 {
			last = name[dot+1:]
		}
		if len(last) > 0 && last[0] >= 'a' && last[0] <= 'z' {
			bare = true
		}
	}
	if !bare {
		return op{kind: opBoxed, planIdx: -1, slot: -1}, nil
	}
	index, ok := reg.byName[name]
	if !ok {
		solo, exists := reg.resultSolo[name]
		if !exists || solo < 0 {
			return op{}, ErrSchema
		}
		index = solo
	}
	target := reg.plans[index]
	if target.Function {
		return op{}, ErrSchema
	}
	return op{kind: opBare, planIdx: index, barePlan: target, slot: -1}, nil
}

func (item *op) acceptsBoxed(plan *Plan) bool {
	if item.acceptAnyBoxed {
		return !strings.HasPrefix(item.typeExpr, "!") || plan.Function
	}
	return !plan.Function && plan.Result == item.typeExpr
}

func (target *Plan) acceptsBare(actual *Plan) bool {
	return actual != nil && !actual.Function && target.sameDeclaration(actual)
}

func (target *Plan) sameDeclaration(actual *Plan) bool {
	if target == nil || actual == nil {
		return false
	}
	if target == actual {
		return true
	}
	if actual.Function != target.Function || actual.Name != target.Name || actual.Constructor != target.Constructor || actual.Result != target.Result || len(actual.ops) != len(target.ops) {
		return false
	}
	for i := range target.ops {
		a, b := &actual.ops[i], &target.ops[i]
		if a.name != b.name || a.typeExpr != b.typeExpr || a.kind != b.kind || a.bit != b.bit || a.slot != b.slot {
			return false
		}
	}
	return true
}

// A shared bit must agree for every member, including flag-only true fields.
func (obj *Object) flagWord(slot int) (uint32, bool) {
	var present, absent uint32
	for ord := obj.plan.ops[slot].flagNext; ord != 0; ord = obj.plan.ops[ord].flagNext {
		op := &obj.plan.ops[ord]
		mask := uint32(1) << op.bit
		if obj.values[ord].kind == KindInvalid {
			absent |= mask
		} else {
			present |= mask
		}
	}
	return present, present&absent == 0
}

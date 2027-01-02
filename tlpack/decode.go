package tlpack

import (
	"encoding/binary"
	"math"
	"math/bits"
	"strconv"
)

const vectorID = 0x1cb5c415
const rawCap = 64 << 10

type Limits struct {
	MaxInput  int
	MaxBytes  int
	MaxVector int
	MaxDepth  int
}

func DefaultLimits() Limits {
	return Limits{MaxInput: 32 << 20, MaxBytes: 16 << 20, MaxVector: 1 << 20, MaxDepth: 64}
}

func (l Limits) normalized() (Limits, bool) {
	if l.MaxInput == 0 && l.MaxBytes == 0 && l.MaxVector == 0 && l.MaxDepth == 0 {
		return DefaultLimits(), true
	}
	if l.MaxInput < 4 || l.MaxBytes < 0 || l.MaxVector < 0 || l.MaxDepth < 1 || l.MaxBytes > l.MaxInput {
		return Limits{}, false
	}
	return l, true
}

// Arena reuses storage for decoded objects and lists. Its zero value is ready
// for use by a single goroutine. Reset invalidates all results in the arena.
type Arena struct {
	objects []*Object
	lists   [][]Value
	objN    int
	listN   int
}

func (a *Arena) Reset() {
	if a == nil {
		return
	}
	// Drop borrowed input and schema references while keeping the value arrays.
	for _, obj := range a.objects[:a.objN] {
		if len(obj.values) <= 64 && obj.dirty != ^uint64(0) {
			for m := obj.dirty; m != 0; m &= m - 1 {
				obj.values[bits.TrailingZeros64(m)] = Value{}
			}
		} else {
			clear(obj.values)
		}
		obj.dirty = 0
		obj.plan = nil
	}
	for _, list := range a.lists[:a.listN] {
		clear(list)
	}
	a.objN = 0
	a.listN = 0
}

func (a *Arena) object(plan *Plan, size int) *Object {
	if a.objN == len(a.objects) {
		a.objects = append(a.objects, &Object{fieldMask: new(fieldMask)})
	}
	obj := a.objects[a.objN]
	a.objN++
	obj.plan = plan
	if cap(obj.values) < size {
		obj.values = make([]Value, size)
	} else {
		obj.values = obj.values[:size]
	}
	return obj
}

func (a *Arena) list(size int) []Value {
	if size == 0 {
		return nil
	}
	if a == nil {
		return make([]Value, size)
	}
	if a.listN == len(a.lists) {
		a.lists = append(a.lists, nil)
	}
	list := a.lists[a.listN]
	a.listN++
	if cap(list) < size {
		list = make([]Value, size)
	} else {
		list = list[:size]
	}
	a.lists[a.listN-1] = list
	return list
}

type decoder struct {
	data   []byte
	pos    int
	depth  int
	limits Limits
	reg    *Registry
	arena  *Arena
	root   []byte
	owned  bool
}

func Decode(data []byte, limits Limits) (*Object, *Unknown, error) {
	return DecodeWith(Current(), data, limits)
}

func DecodeWith(reg *Registry, data []byte, limits Limits) (*Object, *Unknown, error) {
	return DecodeWithArena(reg, data, limits, nil)
}

// DecodeOwnedWith decodes an object whose fields do not alias the input.
// Unlike DecodeWith followed by Copy it builds only the final object graph.
func DecodeOwnedWith(reg *Registry, data []byte, limits Limits) (*Object, *Unknown, error) {
	return decodeWith(reg, data, limits, nil, true)
}

// DecodeWithArena appends object storage to arena until the caller calls Reset.
// Strings and bytes borrow data. Keep data immutable while using the result.
// A nil arena gives the same lifetime as DecodeWith.
func DecodeWithArena(reg *Registry, data []byte, limits Limits, arena *Arena) (*Object, *Unknown, error) {
	return decodeWith(reg, data, limits, arena, false)
}

func decodeWith(reg *Registry, data []byte, limits Limits, arena *Arena, owned bool) (*Object, *Unknown, error) {
	if reg == nil {
		return nil, nil, ErrRegistry
	}
	limits, ok := limits.normalized()
	if !ok || len(data) > limits.MaxInput {
		return nil, nil, ErrLimit
	}
	in := decoder{data: data, limits: limits, reg: reg, arena: arena, root: data, owned: owned}
	constructor, err := in.readU32()
	if err != nil {
		return nil, nil, err
	}
	plan, known := reg.Plan(constructor)
	if !known {
		raw := append([]byte(nil), data...)
		return nil, &Unknown{ID: constructor, Raw: raw}, nil
	}
	obj, err := in.decodeObject(plan)
	if err != nil {
		return nil, nil, err
	}
	if in.remaining() != 0 {
		return nil, nil, ErrCodec
	}
	return obj, nil, nil
}

func DecodeInto(obj *Object, data []byte, limits Limits, arena *Arena) error {
	return DecodeIntoWith(Current(), obj, data, limits, arena)
}

func DecodeIntoWith(reg *Registry, obj *Object, data []byte, limits Limits, arena *Arena) error {
	if reg == nil {
		return ErrRegistry
	}
	if obj == nil {
		return ErrCodec
	}
	limits, ok := limits.normalized()
	if !ok || len(data) > limits.MaxInput {
		return ErrLimit
	}
	in := decoder{data: data, limits: limits, reg: reg, arena: arena, root: data}
	constructor, err := in.readU32()
	if err != nil {
		return err
	}
	plan, known := reg.Plan(constructor)
	if !known {
		return &UnknownError{ID: constructor, Path: []string{}, Raw: bounded(in.root)}
	}
	if obj.plan != plan || obj.fieldMask == nil {
		// An alias can still hold the previous slice and its mask.
		obj.initFields(plan, len(plan.ops))
	} else {
		obj.expand()
		if len(obj.values) <= 64 && obj.dirty != 0 && obj.dirty != ^uint64(0) {
			for m := obj.dirty; m != 0; m &= m - 1 {
				obj.values[bits.TrailingZeros64(m)] = Value{}
			}
		} else {
			clear(obj.values)
		}
	}
	obj.dirty = 0
	obj.plan = plan
	in.depth = 1 // The caller supplies storage for the root object.
	if err := in.decodeFields(obj); err != nil {
		return err
	}
	if in.remaining() != 0 {
		return ErrCodec
	}
	return nil
}

func (d *decoder) remaining() int { return len(d.data) - d.pos }

func (d *decoder) readU32() (uint32, error) {
	if d.remaining() < 4 {
		return 0, ErrCodec
	}
	value := binary.LittleEndian.Uint32(d.data[d.pos:])
	d.pos += 4
	return value, nil
}

func (d *decoder) readU64() (uint64, error) {
	if d.remaining() < 8 {
		return 0, ErrCodec
	}
	value := binary.LittleEndian.Uint64(d.data[d.pos:])
	d.pos += 8
	return value, nil
}

func (d *decoder) readFixed(size int) ([]byte, error) {
	if d.remaining() < size {
		return nil, ErrCodec
	}
	value := d.data[d.pos : d.pos+size : d.pos+size]
	d.pos += size
	return value, nil
}

func (d *decoder) readBytes() ([]byte, error) {
	if d.remaining() < 1 {
		return nil, ErrCodec
	}
	first := int(d.data[d.pos])
	d.pos++
	length := first
	header := 1
	if first == 254 {
		if d.remaining() < 3 {
			return nil, ErrCodec
		}
		length = int(d.data[d.pos]) | int(d.data[d.pos+1])<<8 | int(d.data[d.pos+2])<<16
		d.pos += 3
		header = 4
	} else if first == 255 {
		return nil, ErrCodec
	}
	if length > d.limits.MaxBytes {
		return nil, ErrLimit
	}
	if d.remaining() < length {
		return nil, ErrCodec
	}
	value := d.data[d.pos : d.pos+length : d.pos+length]
	d.pos += length
	padding := (4 - (length+header)&3) & 3
	if d.remaining() < padding {
		return nil, ErrCodec
	}
	switch padding {
	case 1:
		if d.data[d.pos] != 0 {
			return nil, ErrCodec
		}
	case 2:
		if d.data[d.pos]|d.data[d.pos+1] != 0 {
			return nil, ErrCodec
		}
	case 3:
		if d.data[d.pos]|d.data[d.pos+1]|d.data[d.pos+2] != 0 {
			return nil, ErrCodec
		}
	}
	d.pos += padding
	return value, nil
}

func (d *decoder) enter() error {
	if d.depth >= d.limits.MaxDepth {
		return ErrLimit
	}
	d.depth++
	return nil
}

func (d *decoder) decodeObject(plan *Plan) (*Object, error) {
	if d.depth >= d.limits.MaxDepth {
		return nil, ErrLimit
	}
	d.depth++
	var obj *Object
	if d.arena != nil {
		obj = d.arena.object(plan, len(plan.ops))
	} else {
		// Only a leading flags word can be inspected before decoding fields.
		// Compact plans that fit in a smaller slab without optional slots.
		size := len(plan.ops)
		if plan.singleFlagOrd == 0 && size > 8 && len(plan.zeroFlagOps) <= 8 &&
			d.remaining() >= 4 && binary.LittleEndian.Uint32(d.data[d.pos:]) == 0 {
			size = len(plan.zeroFlagOps)
		}
		obj = new(Object)
		obj.initFields(plan, size)
	}
	// Two-long references are common in boxed peer and media objects.
	// Only the schema determines this shape. Keep DecodeInto on its
	// incremental path so partial writes on truncated input are unchanged.
	if plan.longPair {
		d.depth--
		if d.remaining() < 16 {
			return nil, ErrCodec
		}
		raw := d.data[d.pos : d.pos+16]
		obj.values[0] = VInt64(int64(binary.LittleEndian.Uint64(raw)))
		obj.values[1] = VInt64(int64(binary.LittleEndian.Uint64(raw[8:])))
		obj.dirty = 3
		d.pos += 16
		return obj, nil
	}
	err := d.decodeFields(obj)
	d.depth--
	if err != nil {
		return nil, err
	}
	return obj, nil
}

func (d *decoder) decodeFields(obj *Object) error {
	plan := obj.plan
	ops := plan.ops
	vals := obj.values
	var dirty uint64
	if len(ops) > 64 {
		dirty = ^uint64(0)
	}
	if plan.singleFlagOrd >= 0 {
		flagOrd := int(plan.singleFlagOrd)
		for ord := 0; ord < flagOrd; ord++ {
			next := &ops[ord]
			value, err := d.decodeValue(next)
			if err != nil {
				if unknown, ok := err.(*UnknownError); ok {
					unknown.Path[d.depth-1] = next.name
				}
				obj.dirty = dirty
				return err
			}
			vals[ord] = value
			dirty |= 1 << uint(ord)
		}
		word, err := d.readU32()
		if err != nil {
			obj.dirty = dirty
			return err
		}
		vals[flagOrd] = VInt32(int32(word))
		dirty |= 1 << uint(flagOrd)
		if word == 0 {
			for i, ord8 := range plan.zeroFlagOps[plan.zeroFlagStart:] {
				ord := int(ord8)
				next := &ops[ord]
				value, err := d.decodeValue(next)
				if err != nil {
					if unknown, ok := err.(*UnknownError); ok {
						unknown.Path[d.depth-1] = next.name
					}
					obj.dirty = dirty
					return err
				}
				if len(vals) != len(ops) {
					vals[i+1] = value
				} else {
					vals[ord] = value
				}
				dirty |= 1 << uint(ord)
			}
			obj.dirty = dirty
			return nil
		}
		for ord := flagOrd + 1; ord < len(ops); ord++ {
			next := &ops[ord]
			if next.slot >= 0 && word&(1<<next.bit) == 0 {
				continue
			}
			value, err := d.decodeValue(next)
			if err != nil {
				if unknown, ok := err.(*UnknownError); ok {
					unknown.Path[d.depth-1] = next.name
				}
				obj.dirty = dirty
				return err
			}
			vals[ord] = value
			dirty |= 1 << uint(ord)
		}
		obj.dirty = dirty
		return nil
	}
	for ord := range ops {
		next := &ops[ord]
		if next.slot >= 0 {
			word := uint32(vals[next.slot].i)
			if word&(1<<next.bit) == 0 {
				continue
			}
		}
		value, err := d.decodeValue(next)
		if err != nil {
			if unknown, ok := err.(*UnknownError); ok {
				unknown.Path[d.depth-1] = next.name
			}
			obj.dirty = dirty
			return err
		}
		vals[ord] = value
		if uint(ord) < 64 {
			dirty |= 1 << uint(ord)
		}
	}
	obj.dirty = dirty
	return nil
}

func (d *decoder) decodeValue(item *op) (Value, error) {
	switch item.kind {
	case opFlags:
		word, err := d.readU32()
		if err != nil {
			return Value{}, err
		}
		return VInt32(int32(word)), nil
	case opInt32:
		word, err := d.readU32()
		if err != nil {
			return Value{}, err
		}
		return VInt32(int32(word)), nil
	case opInt64:
		word, err := d.readU64()
		if err != nil {
			return Value{}, err
		}
		return VInt64(int64(word)), nil
	case opDouble:
		word, err := d.readU64()
		if err != nil {
			return Value{}, err
		}
		return VFloat64(math.Float64frombits(word)), nil
	case opString:
		raw, err := d.readBytes()
		if err != nil {
			return Value{}, err
		}
		if d.owned {
			return VString(string(raw)), nil
		}
		return BorrowString(raw), nil
	case opBytes:
		raw, err := d.readBytes()
		if err != nil {
			return Value{}, err
		}
		if d.owned {
			return VBytes(raw), nil
		}
		return BorrowBytes(raw), nil
	case opInt128:
		raw, err := d.readFixed(16)
		if err != nil {
			return Value{}, err
		}
		if d.owned {
			return byteValue(KindInt128, append([]byte(nil), raw...), false), nil
		}
		return borrowFixed(KindInt128, raw), nil
	case opInt256:
		raw, err := d.readFixed(32)
		if err != nil {
			return Value{}, err
		}
		if d.owned {
			return byteValue(KindInt256, append([]byte(nil), raw...), false), nil
		}
		return borrowFixed(KindInt256, raw), nil
	case opTrue:
		return VTrue(), nil
	case opBoxed:
		constructor, err := d.readU32()
		if err != nil {
			return Value{}, err
		}
		plan, known := d.reg.Plan(constructor)
		if !known {
			return Value{}, &UnknownError{ID: constructor, Path: make([]string, d.depth), Raw: bounded(d.root)}
		}
		if !item.acceptsBoxed(plan) {
			return Value{}, ErrCodec
		}
		obj, err := d.decodeObject(plan)
		if err != nil {
			return Value{}, err
		}
		return VObject(obj), nil
	case opBare:
		obj, err := d.decodeObject(d.reg.plans[item.planIdx])
		if err != nil {
			return Value{}, err
		}
		return VObject(obj), nil
	case opVector:
		if d.depth >= d.limits.MaxDepth {
			return Value{}, ErrLimit
		}
		d.depth++
		constructor, err := d.readU32()
		if err != nil {
			d.depth--
			return Value{}, err
		}
		if constructor != vectorID {
			d.depth--
			return Value{}, ErrCodec
		}
		v, err := d.decodeList(item.item)
		d.depth--
		return v, err
	case opBareVector:
		if d.depth >= d.limits.MaxDepth {
			return Value{}, ErrLimit
		}
		d.depth++
		v, err := d.decodeList(item.item)
		d.depth--
		return v, err
	}
	return Value{}, ErrCodec
}

func (d *decoder) decodeList(item *op) (Value, error) {
	count, err := d.readU32()
	if err != nil {
		return Value{}, err
	}
	if int64(count) > int64(d.limits.MaxVector) {
		return Value{}, ErrLimit
	}
	minWidth := 0
	switch item.kind {
	case opInt32, opString, opBytes, opBoxed, opBareVector, opFlags:
		minWidth = 4
	case opInt64, opDouble, opVector:
		minWidth = 8
	case opInt128:
		minWidth = 16
	case opInt256:
		minWidth = 32
	}
	if minWidth > 0 && int64(count) > int64(d.remaining()/minWidth) {
		return Value{}, ErrCodec
	}
	list := d.arena.list(int(count))
	for index := range list {
		value, err := d.decodeValue(item)
		if err != nil {
			if unknown, ok := err.(*UnknownError); ok {
				unknown.Path[d.depth-1] = strconv.Itoa(index)
			}
			return Value{}, err
		}
		list[index] = value
	}
	return VList(list), nil
}

func bounded(raw []byte) []byte {
	if len(raw) > rawCap {
		raw = raw[:rawCap]
	}
	return append([]byte(nil), raw...)
}

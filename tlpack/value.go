package tlpack

import (
	"math"
	"math/bits"
	"strconv"
	"unsafe"
)

type Kind uint8

const (
	KindInvalid Kind = iota
	KindInt32
	KindInt64
	KindDouble
	KindString
	KindBytes
	KindTrue
	KindObject
	KindList
	KindUnknown
	KindInt128
	KindInt256
)

// Value holds scalar bits or a length in i. For variable-sized values ptr
// keeps the typed backing array alive. Only KindUnknown needs the extra ID.
type Value struct {
	ptr      unsafe.Pointer
	i        int64
	id       uint32
	kind     Kind
	borrowed bool
}

func byteValue(kind Kind, data []byte, borrowed bool) Value {
	return Value{kind: kind, borrowed: borrowed, ptr: unsafe.Pointer(unsafe.SliceData(data)), i: int64(len(data))}
}

func (v Value) rawBytes() []byte {
	return unsafe.Slice((*byte)(v.ptr), int(v.i))
}

func (v Value) rawObj() *Object {
	return (*Object)(v.ptr)
}

func (v Value) rawList() []Value {
	return unsafe.Slice((*Value)(v.ptr), int(v.i))
}

func VInt32(value int32) Value {
	return Value{kind: KindInt32, i: int64(value)}
}

func VInt64(value int64) Value {
	return Value{kind: KindInt64, i: value}
}

func VFloat64(value float64) Value {
	return Value{kind: KindDouble, i: int64(math.Float64bits(value))}
}

func VString(value string) Value {
	return Value{kind: KindString, ptr: unsafe.Pointer(unsafe.StringData(value)), i: int64(len(value))}
}

func VBytes(value []byte) Value {
	return byteValue(KindBytes, append([]byte(nil), value...), false)
}

func VInt128(value [16]byte) Value {
	cp := new([16]byte)
	*cp = value
	return byteValue(KindInt128, cp[:], false)
}

func VInt256(value [32]byte) Value {
	cp := new([32]byte)
	*cp = value
	return byteValue(KindInt256, cp[:], false)
}

func BorrowString(value []byte) Value {
	return byteValue(KindString, value, true)
}

func BorrowBytes(value []byte) Value {
	return byteValue(KindBytes, value, true)
}

func borrowFixed(kind Kind, value []byte) Value {
	return byteValue(kind, value, true)
}

func VTrue() Value {
	return Value{kind: KindTrue, i: 1}
}

func VObject(value *Object) Value {
	return Value{kind: KindObject, ptr: unsafe.Pointer(value)}
}

func VList(items []Value) Value {
	return Value{kind: KindList, ptr: unsafe.Pointer(unsafe.SliceData(items)), i: int64(len(items))}
}

func VUnknown(value Unknown) Value {
	v := byteValue(KindUnknown, value.Raw, false)
	v.id = value.ID
	return v
}

func (v Value) Kind() Kind { return v.kind }

func (v Value) Borrowed() bool { return v.borrowed }

func (v Value) Int32() (int32, bool) {
	if v.kind != KindInt32 {
		return 0, false
	}
	return int32(v.i), true
}

func (v Value) Int64() (int64, bool) {
	if v.kind != KindInt64 && v.kind != KindInt32 {
		return 0, false
	}
	return v.i, true
}

func (v Value) Float64() (float64, bool) {
	if v.kind != KindDouble {
		return 0, false
	}
	return math.Float64frombits(uint64(v.i)), true
}

func (v Value) String() (string, bool) {
	if v.kind != KindString {
		return "", false
	}
	if !v.borrowed {
		return unsafe.String((*byte)(v.ptr), int(v.i)), true
	}
	return string(v.rawBytes()), true
}

func (v Value) Bytes() ([]byte, bool) {
	if v.kind != KindBytes {
		return nil, false
	}
	return v.rawBytes(), true
}

func (v Value) Int128() ([16]byte, bool) {
	var out [16]byte
	if v.kind != KindInt128 || len(v.rawBytes()) != 16 {
		return out, false
	}
	copy(out[:], v.rawBytes())
	return out, true
}

func (v Value) Int256() ([32]byte, bool) {
	var out [32]byte
	if v.kind != KindInt256 || len(v.rawBytes()) != 32 {
		return out, false
	}
	copy(out[:], v.rawBytes())
	return out, true
}

func (v Value) True() (bool, bool) {
	if v.kind != KindTrue {
		return false, false
	}
	return v.i != 0, true
}

func (v Value) Object() (*Object, bool) {
	if v.kind != KindObject {
		return nil, false
	}
	return v.rawObj(), true
}

func (v Value) List() ([]Value, bool) {
	if v.kind != KindList {
		return nil, false
	}
	return v.rawList(), true
}

func (v Value) Unknown() (Unknown, bool) {
	if v.kind != KindUnknown {
		return Unknown{}, false
	}
	return Unknown{ID: v.id, Raw: v.rawBytes()}, true
}

func (v Value) Copy() Value {
	switch v.kind {
	case KindString:
		if !v.borrowed {
			return v
		}
		return VString(string(v.rawBytes()))
	case KindBytes, KindInt128, KindInt256, KindUnknown:
		out := byteValue(v.kind, append([]byte(nil), v.rawBytes()...), false)
		out.id = v.id
		return out
	case KindObject:
		if v.ptr == nil {
			return Value{kind: KindObject}
		}
		return Value{kind: KindObject, ptr: unsafe.Pointer(v.rawObj().Copy())}
	case KindList:
		items := v.rawList()
		if items == nil {
			return Value{kind: KindList}
		}
		cp := make([]Value, len(items))
		for index := range items {
			cp[index] = items[index].Copy()
		}
		return Value{kind: KindList, ptr: unsafe.Pointer(unsafe.SliceData(cp)), i: int64(len(cp))}
	default:
		return Value{kind: v.kind, i: v.i}
	}
}

type Object struct {
	plan *Plan
	*fieldMask
}

// Shallow Object copies share both their value slots and their occupancy mask.
type fieldMask struct {
	values []Value
	dirty  uint64 // bitmask of written slots for <=64-field plans; ^uint64(0) for >64
}

// The mask and slots share a lifetime independent of the Object handle.
type (
	objSlab2 struct {
		fieldMask
		vals [2]Value
	}
	objSlab4 struct {
		fieldMask
		vals [4]Value
	}
	objSlab8 struct {
		fieldMask
		vals [8]Value
	}
	objSlab16 struct {
		fieldMask
		vals [16]Value
	}
	objSlab24 struct {
		fieldMask
		vals [24]Value
	}
)

func NewObject(plan *Plan) *Object {
	o := new(Object)
	o.initFields(plan, len(plan.ops))
	return o
}

func (o *Object) initFields(plan *Plan, n int) {
	o.plan = plan
	switch {
	case n == 0:
		o.fieldMask = new(fieldMask)
	case n <= 2:
		s := new(objSlab2)
		o.fieldMask = &s.fieldMask
		o.values = s.vals[:n]
	case n <= 4:
		s := new(objSlab4)
		o.fieldMask = &s.fieldMask
		o.values = s.vals[:n]
	case n <= 8:
		s := new(objSlab8)
		o.fieldMask = &s.fieldMask
		o.values = s.vals[:n]
	case n <= 16:
		s := new(objSlab16)
		o.fieldMask = &s.fieldMask
		o.values = s.vals[:n]
	case n <= 24:
		s := new(objSlab24)
		o.fieldMask = &s.fieldMask
		o.values = s.vals[:n]
	default:
		o.fieldMask = &fieldMask{values: make([]Value, n)}
	}
}

// Zero-flag decodes can store just the required slots, in wire order.
// Expand on the first write through any shallow copy of the object.
func (o *Object) slot(index int) Value {
	if len(o.values) == len(o.plan.ops) {
		return o.values[index]
	}
	bit := uint64(1) << uint(index)
	if o.dirty&bit == 0 {
		return Value{}
	}
	return o.values[bits.OnesCount64(o.dirty&(bit-1))]
}

func (o *Object) expand() {
	if o.plan == nil || len(o.values) == len(o.plan.ops) {
		return
	}
	values := make([]Value, len(o.plan.ops))
	for i, ord := range o.plan.zeroFlagOps {
		values[ord] = o.values[i]
	}
	clear(o.values)
	o.values = values
}

func (o *Object) setSlot(index int, value Value) {
	o.expand()
	if value.kind == KindInvalid {
		o.values[index] = Value{}
		if uint(index) < 64 && o.dirty != ^uint64(0) {
			o.dirty &^= 1 << uint(index)
		}
		return
	}
	o.values[index] = value
	if uint(index) < 64 {
		o.dirty |= 1 << uint(index)
	} else {
		o.dirty = ^uint64(0)
	}
}

func (o *Object) Plan() *Plan {
	if o == nil {
		return nil
	}
	return o.plan
}

func (o *Object) Len() int {
	if o == nil || o.plan == nil {
		return 0
	}
	return len(o.plan.ops)
}

func (o *Object) ValueAt(index int) (Value, bool) {
	if o == nil || index < 0 || index >= o.Len() {
		return Value{}, false
	}
	return o.slot(index), true
}

func (o *Object) SetValueAt(index int, value Value) bool {
	if o == nil || index < 0 || index >= o.Len() {
		return false
	}
	o.setSlot(index, value)
	return true
}

func (o *Object) Field(name string) (Value, bool) {
	if o == nil || o.plan == nil {
		return Value{}, false
	}
	index, ok := o.plan.FieldIndex(name)
	if !ok {
		return Value{}, false
	}
	return o.slot(index), true
}

func (o *Object) Set(name string, value Value) bool {
	if o == nil || o.plan == nil {
		return false
	}
	index, ok := o.plan.FieldIndex(name)
	if !ok {
		return false
	}
	o.setSlot(index, value)
	return true
}

func (o *Object) EachField(fn func(name string, value Value) bool) {
	if o == nil || o.plan == nil {
		return
	}
	for ord := range o.plan.ops {
		v := o.slot(ord)
		if v.kind == KindInvalid {
			continue
		}
		if !fn(o.plan.ops[ord].name, v) {
			return
		}
	}
}

func (o *Object) At(path string) (Value, bool) {
	current := VObject(o)
	for start := 0; start <= len(path); {
		end := start
		for end < len(path) && path[end] != '.' {
			end++
		}
		segment := path[start:end]
		switch current.kind {
		case KindObject:
			next, ok := current.rawObj().Field(segment)
			if !ok {
				return Value{}, false
			}
			current = next
		case KindList:
			items := current.rawList()
			index, err := strconv.Atoi(segment)
			if err != nil || index < 0 || index >= len(items) {
				return Value{}, false
			}
			current = items[index]
		default:
			return Value{}, false
		}
		if end == len(path) {
			break
		}
		start = end + 1
	}
	return current, true
}

func (o *Object) Copy() *Object {
	if o == nil {
		return nil
	}
	if o.plan == nil {
		if o.fieldMask == nil {
			return new(Object)
		}
		out := new(Object)
		out.initFields(nil, len(o.values))
		for index := range o.values {
			out.setSlot(index, o.values[index].Copy())
		}
		return out
	}
	out := NewObject(o.plan)
	if o.fieldMask != nil && len(o.values) <= 64 && o.dirty != 0 && o.dirty != ^uint64(0) {
		out.dirty = o.dirty
		for m := o.dirty; m != 0; m &= m - 1 {
			idx := bits.TrailingZeros64(m)
			out.values[idx] = o.slot(idx).Copy()
		}
		return out
	}
	for index := range o.values {
		if o.values[index].kind != KindInvalid {
			out.setSlot(index, o.values[index].Copy())
		}
	}
	return out
}

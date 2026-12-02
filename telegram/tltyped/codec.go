package tltyped

import (
	"encoding/binary"
	"errors"
	"math"
	"reflect"
	"strings"
	"sync"
)

var ErrCodec = errors.New("gtg typed TL: invalid value")
var ErrLimit = errors.New("gtg typed TL: limit exceeded")
var ErrShortBuffer = errors.New("gtg typed TL: short output buffer")

const vectorConstructor uint32 = 0x1cb5c415

type Bytes []byte
type String []byte
type Int128 [16]byte
type Int256 [32]byte

type BufferPool struct {
	size int
	pool sync.Pool
}

type Limits struct {
	MaxInput  int
	MaxBytes  int
	MaxVector int
	MaxDepth  int
}

type Value interface {
	TLID() uint32
	TLName() string
}

type Unknown struct {
	Constructor uint32
	Raw         []byte
	Borrowed    bool
}

type Field struct {
	Name  string
	Type  string
	Flag  int
	Index int
}

type Descriptor struct {
	Name        string
	Constructor uint32
	Result      string
	Function    bool
	Fields      []Field
}

type Factory func() Value

type entry struct {
	descriptor Descriptor
	factory    Factory
}

type Registry struct {
	byID   map[uint32]entry
	byName map[string]entry
	limits Limits
}

type decoder struct {
	registry *Registry
	data     []byte
	position int
	depth    int
	borrowed bool
}

type encoder struct {
	registry *Registry
	data     []byte
}

func DefaultLimits() Limits {
	return Limits{MaxInput: 32 << 20, MaxBytes: 16 << 20, MaxVector: 1 << 20, MaxDepth: 64}
}

func NewBufferPool(size int) *BufferPool {
	if size < 0 {
		size = 0
	}
	return &BufferPool{size: size}
}

func (x *BufferPool) Get() []byte {
	if x == nil {
		return nil
	}
	if value, ok := x.pool.Get().([]byte); ok {
		return value[:0]
	}
	return make([]byte, 0, x.size)
}

func (x *BufferPool) Put(value []byte) {
	if x == nil || cap(value) < x.size || cap(value) > x.size*4+1 {
		return
	}
	clear(value)
	x.pool.Put(value[:0])
}

func NewRegistry(limits Limits) (*Registry, error) {
	value, ok := normalizeLimits(limits)
	if !ok {
		return nil, ErrLimit
	}
	return &Registry{byID: make(map[uint32]entry), byName: make(map[string]entry), limits: value}, nil
}

func (x *Registry) Register(descriptor Descriptor, factory Factory) error {
	if x == nil || factory == nil || !validDescriptor(descriptor) {
		return ErrCodec
	}
	if _, exists := x.byID[descriptor.Constructor]; exists {
		return ErrCodec
	}
	if _, exists := x.byName[descriptor.Name]; exists {
		return ErrCodec
	}
	probe := factory()
	if probe == nil || probe.TLID() != descriptor.Constructor || probe.TLName() != descriptor.Name {
		return ErrCodec
	}
	descriptor.Fields = append([]Field(nil), descriptor.Fields...)
	item := entry{descriptor: descriptor, factory: factory}
	x.byID[descriptor.Constructor] = item
	x.byName[descriptor.Name] = item
	return nil
}

func (x *Registry) DecodeBorrowed(data []byte) (Value, error) {
	return x.decode(data, true)
}

func (x *Registry) DecodeOwned(data []byte) (Value, error) {
	return x.decode(data, false)
}

func (x *Registry) EncodeAppend(dst []byte, value Value) ([]byte, error) {
	if x == nil || value == nil {
		return nil, ErrCodec
	}
	out := encoder{registry: x, data: dst}
	if err := out.value(value); err != nil {
		return nil, err
	}
	return out.data, nil
}

func (x *Registry) EncodeInto(dst []byte, value Value) (int, error) {
	if x == nil || value == nil {
		return 0, ErrCodec
	}
	out := encoder{registry: x, data: dst[:0]}
	if err := out.value(value); err != nil {
		return 0, err
	}
	return len(out.data), nil
}

func (x Bytes) Copy() Bytes {
	return append(Bytes(nil), x...)
}

func (x String) Copy() String {
	return append(String(nil), x...)
}

func (x String) String() string {
	return string(x)
}

func (x Unknown) TLID() uint32 {
	return x.Constructor
}

func (x Unknown) TLName() string {
	return "unknown"
}

func (x Unknown) Copy() Unknown {
	x.Raw = append([]byte(nil), x.Raw...)
	x.Borrowed = false
	return x
}

func (x *Registry) decode(data []byte, borrowed bool) (Value, error) {
	if x == nil || len(data) < 4 {
		return nil, ErrCodec
	}
	if len(data) > x.limits.MaxInput {
		return nil, ErrLimit
	}
	in := decoder{registry: x, data: data, borrowed: borrowed}
	value, err := in.object()
	if err != nil {
		return nil, err
	}
	if in.position != len(data) {
		return nil, ErrCodec
	}
	return value, nil
}

func (x *decoder) object() (Value, error) {
	if x.depth == x.registry.limits.MaxDepth {
		return nil, ErrLimit
	}
	start := x.position
	constructor, err := x.u32()
	if err != nil {
		return nil, err
	}
	item, ok := x.registry.byID[constructor]
	if !ok {
		raw := x.data[start:]
		x.position = len(x.data)
		if !x.borrowed {
			raw = append([]byte(nil), raw...)
		}
		return Unknown{Constructor: constructor, Raw: raw, Borrowed: x.borrowed}, nil
	}
	value := item.factory()
	raw := reflect.ValueOf(value)
	if raw.Kind() != reflect.Pointer || raw.IsNil() {
		return nil, ErrCodec
	}
	body := raw.Elem()
	if body.Kind() != reflect.Struct {
		return nil, ErrCodec
	}
	x.depth++
	defer func() { x.depth-- }()
	flags := make(map[string]uint32, 2)
	for _, field := range item.descriptor.Fields {
		if field.Index < 0 || field.Index >= body.NumField() {
			return nil, ErrCodec
		}
		target := body.Field(field.Index)
		if !target.CanSet() {
			return nil, ErrCodec
		}
		if field.Type == "#" {
			bits, err := x.u32()
			if err != nil {
				return nil, err
			}
			if target.Kind() != reflect.Uint32 {
				return nil, ErrCodec
			}
			target.SetUint(uint64(bits))
			flags[field.Name] = bits
			continue
		}
		if field.Flag >= 0 && flags[flagName(field.Type)]&(1<<field.Flag) == 0 {
			continue
		}
		if baseType(field.Type) == "true" {
			if target.Kind() != reflect.Bool {
				return nil, ErrCodec
			}
			target.SetBool(true)
			continue
		}
		decoded, err := x.field(baseType(field.Type), target.Type())
		if err != nil {
			return nil, err
		}
		if err := assign(target, decoded); err != nil {
			return nil, err
		}
	}
	return value, nil
}

func (x *decoder) field(name string, target reflect.Type) (reflect.Value, error) {
	if target.Kind() == reflect.Pointer {
		value, err := x.field(name, target.Elem())
		if err != nil {
			return reflect.Value{}, err
		}
		pointer := reflect.New(target.Elem())
		pointer.Elem().Set(value)
		return pointer, nil
	}
	if element, vector := vectorElement(name); vector {
		constructor, err := x.u32()
		if err != nil || constructor != vectorConstructor {
			return reflect.Value{}, ErrCodec
		}
		count, err := x.u32()
		if err != nil {
			return reflect.Value{}, err
		}
		if int64(count) > int64(x.registry.limits.MaxVector) || target.Kind() != reflect.Slice {
			return reflect.Value{}, ErrLimit
		}
		out := reflect.MakeSlice(target, int(count), int(count))
		for index := 0; index < int(count); index++ {
			value, err := x.field(element, target.Elem())
			if err != nil {
				return reflect.Value{}, err
			}
			out.Index(index).Set(value)
		}
		return out, nil
	}
	switch name {
	case "int", "#":
		value, err := x.u32()
		if err != nil {
			return reflect.Value{}, err
		}
		return reflect.ValueOf(int32(value)), nil
	case "long":
		value, err := x.u64()
		if err != nil {
			return reflect.Value{}, err
		}
		return reflect.ValueOf(int64(value)), nil
	case "double":
		value, err := x.u64()
		if err != nil {
			return reflect.Value{}, err
		}
		return reflect.ValueOf(math.Float64frombits(value)), nil
	case "string":
		value, err := x.bytes()
		if err != nil {
			return reflect.Value{}, err
		}
		if target.Kind() == reflect.String {
			return reflect.ValueOf(string(value)), nil
		}
		return reflect.ValueOf(String(value)), nil
	case "bytes":
		value, err := x.bytes()
		if err != nil {
			return reflect.Value{}, err
		}
		return reflect.ValueOf(Bytes(value)), nil
	case "int128":
		value, err := x.fixed(16)
		if err != nil {
			return reflect.Value{}, err
		}
		var out Int128
		copy(out[:], value)
		return reflect.ValueOf(out), nil
	case "int256":
		value, err := x.fixed(32)
		if err != nil {
			return reflect.Value{}, err
		}
		var out Int256
		copy(out[:], value)
		return reflect.ValueOf(out), nil
	default:
		value, err := x.object()
		if err != nil {
			return reflect.Value{}, err
		}
		return reflect.ValueOf(value), nil
	}
}

func (x *encoder) value(value Value) error {
	if unknown, ok := value.(Unknown); ok {
		return x.raw(unknown.Raw)
	}
	item, ok := x.registry.byID[value.TLID()]
	if !ok || value.TLName() != item.descriptor.Name {
		return ErrCodec
	}
	body := reflect.ValueOf(value)
	if body.Kind() != reflect.Pointer || body.IsNil() || body.Elem().Kind() != reflect.Struct {
		return ErrCodec
	}
	body = body.Elem()
	if err := x.u32(item.descriptor.Constructor); err != nil {
		return err
	}
	flags := make(map[string]uint32, 2)
	for _, field := range item.descriptor.Fields {
		if field.Type != "#" {
			continue
		}
		value := body.Field(field.Index)
		if value.Kind() != reflect.Uint32 {
			return ErrCodec
		}
		flags[field.Name] = uint32(value.Uint())
	}
	for _, field := range item.descriptor.Fields {
		if field.Flag < 0 {
			continue
		}
		name := flagName(field.Type)
		bits, ok := flags[name]
		if !ok {
			return ErrCodec
		}
		value := body.Field(field.Index)
		present := optionalPresent(baseType(field.Type), value)
		if present {
			bits |= 1 << field.Flag
		} else {
			bits &^= 1 << field.Flag
		}
		flags[name] = bits
	}
	for _, field := range item.descriptor.Fields {
		value := body.Field(field.Index)
		if field.Type == "#" {
			if err := x.u32(flags[field.Name]); err != nil {
				return err
			}
			continue
		}
		if field.Flag >= 0 && flags[flagName(field.Type)]&(1<<field.Flag) == 0 {
			continue
		}
		if baseType(field.Type) == "true" {
			continue
		}
		if err := x.field(baseType(field.Type), value); err != nil {
			return err
		}
	}
	return nil
}

func (x *encoder) field(name string, value reflect.Value) error {
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return ErrCodec
		}
		value = value.Elem()
	}
	if element, vector := vectorElement(name); vector {
		if value.Kind() != reflect.Slice || value.Len() > x.registry.limits.MaxVector {
			return ErrLimit
		}
		if err := x.u32(vectorConstructor); err != nil {
			return err
		}
		if err := x.u32(uint32(value.Len())); err != nil {
			return err
		}
		for index := 0; index < value.Len(); index++ {
			if err := x.field(element, value.Index(index)); err != nil {
				return err
			}
		}
		return nil
	}
	switch name {
	case "int", "#":
		if value.Kind() != reflect.Int32 {
			return ErrCodec
		}
		return x.u32(uint32(value.Int()))
	case "long":
		if value.Kind() != reflect.Int64 {
			return ErrCodec
		}
		return x.u64(uint64(value.Int()))
	case "double":
		if value.Kind() != reflect.Float64 {
			return ErrCodec
		}
		return x.u64(math.Float64bits(value.Float()))
	case "string":
		switch value.Type() {
		case reflect.TypeOf(String{}):
			return x.bytes([]byte(value.Interface().(String)))
		case reflect.TypeOf(""):
			return x.bytes([]byte(value.String()))
		}
		return ErrCodec
	case "bytes":
		if value.Type() != reflect.TypeOf(Bytes{}) {
			return ErrCodec
		}
		return x.bytes([]byte(value.Interface().(Bytes)))
	case "int128":
		if value.Type() != reflect.TypeOf(Int128{}) {
			return ErrCodec
		}
		fixed := value.Interface().(Int128)
		return x.raw(fixed[:])
	case "int256":
		if value.Type() != reflect.TypeOf(Int256{}) {
			return ErrCodec
		}
		fixed := value.Interface().(Int256)
		return x.raw(fixed[:])
	default:
		if value.Kind() != reflect.Interface || value.IsNil() {
			return ErrCodec
		}
		object, ok := value.Interface().(Value)
		if !ok {
			return ErrCodec
		}
		return x.value(object)
	}
}

func (x *decoder) u32() (uint32, error) {
	if len(x.data)-x.position < 4 {
		return 0, ErrCodec
	}
	value := binary.LittleEndian.Uint32(x.data[x.position:])
	x.position += 4
	return value, nil
}

func (x *decoder) u64() (uint64, error) {
	if len(x.data)-x.position < 8 {
		return 0, ErrCodec
	}
	value := binary.LittleEndian.Uint64(x.data[x.position:])
	x.position += 8
	return value, nil
}

func (x *decoder) fixed(length int) ([]byte, error) {
	if length < 0 || len(x.data)-x.position < length {
		return nil, ErrCodec
	}
	value := x.data[x.position : x.position+length]
	x.position += length
	if x.borrowed {
		return value, nil
	}
	return append([]byte(nil), value...), nil
}

func (x *decoder) bytes() ([]byte, error) {
	if x.position == len(x.data) {
		return nil, ErrCodec
	}
	first := int(x.data[x.position])
	x.position++
	length := first
	header := 1
	if first == 254 {
		if len(x.data)-x.position < 3 {
			return nil, ErrCodec
		}
		length = int(x.data[x.position]) | int(x.data[x.position+1])<<8 | int(x.data[x.position+2])<<16
		x.position += 3
		header = 4
	}
	if first == 255 || length > x.registry.limits.MaxBytes || len(x.data)-x.position < length {
		return nil, ErrLimit
	}
	value := x.data[x.position : x.position+length]
	x.position += length
	padding := (4 - (header+length)%4) % 4
	if len(x.data)-x.position < padding {
		return nil, ErrCodec
	}
	for _, item := range x.data[x.position : x.position+padding] {
		if item != 0 {
			return nil, ErrCodec
		}
	}
	x.position += padding
	if x.borrowed {
		return value, nil
	}
	return append([]byte(nil), value...), nil
}

func (x *encoder) u32(value uint32) error {
	var data [4]byte
	binary.LittleEndian.PutUint32(data[:], value)
	return x.raw(data[:])
}

func (x *encoder) u64(value uint64) error {
	var data [8]byte
	binary.LittleEndian.PutUint64(data[:], value)
	return x.raw(data[:])
}

func (x *encoder) bytes(value []byte) error {
	if len(value) > x.registry.limits.MaxBytes || len(value) >= 1<<24 {
		return ErrLimit
	}
	if len(value) < 254 {
		if err := x.raw([]byte{byte(len(value))}); err != nil {
			return err
		}
	} else {
		if err := x.raw([]byte{254, byte(len(value)), byte(len(value) >> 8), byte(len(value) >> 16)}); err != nil {
			return err
		}
	}
	if err := x.raw(value); err != nil {
		return err
	}
	header := 1
	if len(value) >= 254 {
		header = 4
	}
	padding := (4 - (header+len(value))%4) % 4
	if padding != 0 {
		var zero [3]byte
		return x.raw(zero[:padding])
	}
	return nil
}

func (x *encoder) raw(value []byte) error {
	if len(value) > cap(x.data)-len(x.data) {
		return ErrShortBuffer
	}
	x.data = append(x.data, value...)
	return nil
}

func optionalPresent(name string, value reflect.Value) bool {
	if name == "true" {
		return value.Kind() == reflect.Bool && value.Bool()
	}
	if value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface || value.Kind() == reflect.Slice {
		return !value.IsNil()
	}
	return true
}

func assign(target reflect.Value, value reflect.Value) error {
	if value.Type().AssignableTo(target.Type()) {
		target.Set(value)
		return nil
	}
	if target.Kind() == reflect.Interface && value.Type().Implements(target.Type()) {
		target.Set(value)
		return nil
	}
	return ErrCodec
}

func normalizeLimits(value Limits) (Limits, bool) {
	if value.MaxInput == 0 && value.MaxBytes == 0 && value.MaxVector == 0 && value.MaxDepth == 0 {
		return DefaultLimits(), true
	}
	if value.MaxInput < 4 || value.MaxBytes < 0 || value.MaxBytes > value.MaxInput || value.MaxVector < 0 || value.MaxDepth < 1 {
		return Limits{}, false
	}
	return value, true
}

func validDescriptor(value Descriptor) bool {
	if value.Name == "" || value.Constructor == 0 || value.Result == "" {
		return false
	}
	seen := make(map[string]struct{}, len(value.Fields))
	for _, field := range value.Fields {
		if field.Name == "" || field.Type == "" || field.Index < 0 || field.Flag < -1 || field.Flag > 31 {
			return false
		}
		if _, exists := seen[field.Name]; exists {
			return false
		}
		seen[field.Name] = struct{}{}
	}
	return true
}

func baseType(value string) string {
	if index := strings.IndexByte(value, '?'); index >= 0 {
		value = value[index+1:]
	}
	value = strings.TrimPrefix(value, "!")
	value = strings.TrimPrefix(value, "%")
	return value
}

func flagName(value string) string {
	index := strings.IndexByte(value, '.')
	if index < 0 {
		return ""
	}
	return value[:index]
}

func vectorElement(value string) (string, bool) {
	if strings.HasPrefix(value, "Vector<") && strings.HasSuffix(value, ">") {
		return value[7 : len(value)-1], true
	}
	if strings.HasPrefix(value, "vector<") && strings.HasSuffix(value, ">") {
		return value[7 : len(value)-1], true
	}
	return "", false
}

package tl

import (
	"encoding/binary"
	"errors"
	"math"
	"strings"
)

var ErrCodec = errors.New("gtg: invalid TL value")

type Dynamic struct {
	Name   string
	Fields map[string]any
}

type Unknown struct {
	Constructor uint32
	Data        []byte
	Borrowed    bool
}

func (x Unknown) Clone() Unknown {
	x.Data = append([]byte(nil), x.Data...)
	x.Borrowed = false
	return x
}

func (x *Schema) Encode(value Dynamic) ([]byte, error) {
	if x == nil {
		return nil, ErrCodec
	}
	declaration, ok := x.Declaration(value.Name)
	if !ok {
		return nil, ErrCodec
	}
	out := encoder{data: make([]byte, 0, 128)}
	out.u32(declaration.Constructor)
	if err := x.encodeFields(&out, declaration, value.Fields); err != nil {
		clear(out.data)
		return nil, err
	}
	return out.data, nil
}

func (x *Schema) Decode(data []byte) (Dynamic, *Unknown, error) {
	return x.decode(data, DefaultLimits(), false)
}

func (x *Schema) DecodeWithLimits(data []byte, limits Limits) (Dynamic, *Unknown, error) {
	return x.decode(data, limits, false)
}

func (x *Schema) DecodeExpect(data []byte, expect string) (any, *Unknown, error) {
	_, vector := vectorElement(expect)
	_, bare, bareErr := x.bareDeclaration(expect)
	if bareErr != nil {
		return nil, nil, bareErr
	}
	scalar := false
	switch expect {
	case "int", "long", "double", "string", "bytes", "int128", "int256":
		scalar = true
	}
	if vector || scalar || bare {
		if x == nil {
			return nil, nil, ErrSchema
		}
		limits, ok := DefaultLimits().normalized()
		if !ok {
			return nil, nil, ErrCodec
		}
		if len(data) > limits.MaxInput {
			return nil, nil, ErrLimit
		}
		in := decoder{data: data, limits: limits}
		value, unknown, err := x.decodeType(&in, expect)
		if err != nil {
			return nil, nil, err
		}
		if unknown != nil {
			return nil, unknown, nil
		}
		if in.remaining() != 0 {
			return nil, nil, ErrCodec
		}
		return value, nil, nil
	}
	value, unknown, err := x.Decode(data)
	if err != nil {
		return nil, nil, err
	}
	return value, unknown, nil
}

func (x *Schema) DecodeZeroCopy(data []byte) (Dynamic, *Unknown, error) {
	return x.decode(data, DefaultLimits(), true)
}

func (x *Schema) DecodeZeroCopyWithLimits(data []byte, limits Limits) (Dynamic, *Unknown, error) {
	return x.decode(data, limits, true)
}

func (x *Schema) decode(data []byte, limits Limits, borrowed bool) (Dynamic, *Unknown, error) {
	limits, ok := limits.normalized()
	if x == nil || !ok || len(data) < 4 {
		return Dynamic{}, nil, ErrCodec
	}
	if len(data) > limits.MaxInput {
		return Dynamic{}, nil, ErrLimit
	}
	in := decoder{data: data, limits: limits, borrowed: borrowed}
	constructor, err := in.u32()
	if err != nil {
		return Dynamic{}, nil, ErrCodec
	}
	declaration, ok := x.Constructor(constructor)
	if !ok {
		unknown := &Unknown{Constructor: constructor, Borrowed: borrowed}
		if borrowed {
			unknown.Data = data
		} else {
			unknown.Data = append([]byte(nil), data...)
		}
		return Dynamic{}, unknown, nil
	}
	value, err := x.decodeDeclared(&in, declaration)
	if err != nil {
		return Dynamic{}, nil, err
	}
	if in.remaining() != 0 {
		return Dynamic{}, nil, ErrCodec
	}
	return value, nil, nil
}

func (x *Schema) encodeFields(out *encoder, declaration Declaration, fields map[string]any) error {
	if out.err != nil {
		return out.err
	}
	if out.depth >= DefaultLimits().MaxDepth {
		return ErrLimit
	}
	out.depth++
	defer func() { out.depth-- }()
	presence := func(field Field) bool {
		if bareType(field.Type) == "true" {
			return boolean(fields[field.Name])
		}
		_, ok := fields[field.Name]
		return ok
	}
	type flagWord struct {
		name  string
		value uint32
	}
	var stack [32]flagWord
	words := stack[:0]
	lookup := func(name string) (int, bool) {
		for index := range words {
			if words[index].name == name {
				return index, true
			}
		}
		return 0, false
	}
	for _, field := range declaration.Fields {
		if field.Type != "#" {
			continue
		}
		value := uint32(0)
		if supplied, ok := fields[field.Name]; ok {
			number, ok := unsigned(supplied)
			if !ok {
				return ErrCodec
			}
			value = number
		}
		if index, ok := lookup(field.Name); ok {
			words[index].value = value
		} else {
			words = append(words, flagWord{name: field.Name, value: value})
		}
	}
	for index, field := range declaration.Fields {
		if field.Flag < 0 {
			continue
		}
		flagName := optionalFlagName(field.Type)
		for _, other := range declaration.Fields[index+1:] {
			if other.Flag == field.Flag && optionalFlagName(other.Type) == flagName && presence(field) != presence(other) {
				return ErrCodec
			}
		}
	}
	for _, field := range declaration.Fields {
		if field.Flag < 0 {
			continue
		}
		flagName := optionalFlagName(field.Type)
		position, ok := lookup(flagName)
		if !ok {
			return ErrCodec
		}
		if presence(field) {
			words[position].value |= 1 << field.Flag
		} else {
			words[position].value &^= 1 << field.Flag
		}
	}
	for _, field := range declaration.Fields {
		if field.Type == "#" {
			position, ok := lookup(field.Name)
			if !ok {
				return ErrCodec
			}
			out.u32(words[position].value)
			continue
		}
		if field.Flag >= 0 {
			position, ok := lookup(optionalFlagName(field.Type))
			if !ok {
				return ErrCodec
			}
			if words[position].value&(1<<field.Flag) == 0 {
				continue
			}
		}
		if bareType(field.Type) == "true" {
			continue
		}
		value, ok := fields[field.Name]
		if !ok {
			return ErrCodec
		}
		if err := x.encodeType(out, bareType(field.Type), value); err != nil {
			return err
		}
	}
	return out.err
}

func (x *Schema) encodeType(out *encoder, typeName string, value any) error {
	if out.err != nil {
		return out.err
	}
	switch typeName {
	case "int":
		integer, ok := signed32(value)
		if !ok {
			return ErrCodec
		}
		out.u32(uint32(integer))
		return nil
	case "long":
		integer, ok := signed64(value)
		if !ok {
			return ErrCodec
		}
		out.u64(uint64(integer))
		return nil
	case "double":
		value, ok := value.(float64)
		if !ok {
			return ErrCodec
		}
		out.u64(math.Float64bits(value))
		return nil
	case "string":
		text, ok := value.(string)
		if !ok {
			return ErrCodec
		}
		out.bytes([]byte(text))
		return nil
	case "bytes":
		data, ok := value.([]byte)
		if !ok {
			return ErrCodec
		}
		out.bytes(data)
		return nil
	case "int128":
		return encodeFixed(out, value, 16)
	case "int256":
		return encodeFixed(out, value, 32)
	}
	if item, ok := vectorElement(typeName); ok {
		items, ok := value.([]any)
		if !ok {
			return ErrCodec
		}
		if len(items) > DefaultLimits().MaxVector || out.depth >= DefaultLimits().MaxDepth {
			return ErrLimit
		}
		out.depth++
		defer func() { out.depth-- }()
		if strings.HasPrefix(typeName, "Vector<") {
			vector, ok := x.Declaration("vector")
			if !ok {
				return ErrCodec
			}
			out.u32(vector.Constructor)
		}
		out.u32(uint32(len(items)))
		for _, value := range items {
			if err := x.encodeType(out, item, value); err != nil {
				return err
			}
		}
		return out.err
	}
	object, ok := value.(Dynamic)
	if !ok {
		return ErrCodec
	}
	declaration, ok := x.Declaration(object.Name)
	if !ok {
		return ErrCodec
	}
	barePlan, bare, err := x.bareDeclaration(typeName)
	if err != nil {
		return err
	}
	if bare {
		if barePlan.Name != declaration.Name {
			return ErrCodec
		}
	} else {
		out.u32(declaration.Constructor)
	}
	return x.encodeFields(out, declaration, object.Fields)
}

func (x *Schema) decodeDeclared(in *decoder, declaration Declaration) (Dynamic, error) {
	if !in.enter() {
		return Dynamic{}, ErrLimit
	}
	defer in.leave()
	result := Dynamic{Name: declaration.Name, Fields: make(map[string]any, len(declaration.Fields))}
	flags := make(map[string]uint32)
	for _, field := range declaration.Fields {
		if field.Type == "#" {
			value, err := in.u32()
			if err != nil {
				return Dynamic{}, ErrCodec
			}
			flags[field.Name] = value
			result.Fields[field.Name] = int32(value)
			continue
		}
		if field.Flag >= 0 && flags[optionalFlagName(field.Type)]&(1<<field.Flag) == 0 {
			continue
		}
		if bareType(field.Type) == "true" {
			result.Fields[field.Name] = true
			continue
		}
		value, unknown, err := x.decodeType(in, bareType(field.Type))
		if err != nil {
			return Dynamic{}, err
		}
		if unknown != nil {
			result.Fields[field.Name] = *unknown
		} else {
			result.Fields[field.Name] = value
		}
	}
	return result, nil
}

func (x *Schema) decodeType(in *decoder, typeName string) (any, *Unknown, error) {
	switch typeName {
	case "int":
		value, err := in.u32()
		return int32(value), nil, err
	case "long":
		value, err := in.u64()
		return int64(value), nil, err
	case "double":
		value, err := in.u64()
		return math.Float64frombits(value), nil, err
	case "string":
		value, err := in.bytes()
		return string(value), nil, err
	case "bytes":
		value, err := in.bytes()
		if err != nil {
			return nil, nil, err
		}
		if in.borrowed {
			return value, nil, nil
		}
		return append([]byte(nil), value...), nil, nil
	case "int128":
		return in.fixed(16)
	case "int256":
		return in.fixed(32)
	}
	if item, ok := vectorElement(typeName); ok {
		if !in.enter() {
			return nil, nil, ErrLimit
		}
		defer in.leave()
		if strings.HasPrefix(typeName, "Vector<") {
			constructor, err := in.u32()
			if err != nil {
				return nil, nil, err
			}
			vector, ok := x.Declaration("vector")
			if !ok || constructor != vector.Constructor {
				return nil, nil, ErrCodec
			}
		}
		count, err := in.u32()
		if err != nil {
			return nil, nil, ErrCodec
		}
		if int64(count) > int64(in.limits.MaxVector) {
			return nil, nil, ErrLimit
		}
		result := make([]any, count)
		for index := range result {
			value, unknown, err := x.decodeType(in, item)
			if err != nil {
				return nil, nil, err
			}
			if unknown != nil {
				result[index] = *unknown
			} else {
				result[index] = value
			}
		}
		return result, nil, nil
	}
	if plan, bare, err := x.bareDeclaration(typeName); bare || err != nil {
		if err != nil {
			return nil, nil, err
		}
		value, err := x.decodeDeclared(in, plan)
		return value, nil, err
	}
	constructor, err := in.u32()
	if err != nil {
		return nil, nil, err
	}
	declaration, ok := x.Constructor(constructor)
	if !ok {
		data := in.data[in.pos-4:]
		if in.borrowed {
			return nil, &Unknown{Constructor: constructor, Data: data, Borrowed: true}, nil
		}
		return nil, &Unknown{Constructor: constructor, Data: append([]byte(nil), data...)}, nil
	}
	value, err := x.decodeDeclared(in, declaration)
	if err != nil {
		return nil, nil, err
	}
	return value, nil, nil
}

type encoder struct {
	data  []byte
	depth int
	err   error
}

func (x *encoder) u32(value uint32) {
	var raw [4]byte
	binary.LittleEndian.PutUint32(raw[:], value)
	x.fixed(raw[:])
}

func (x *encoder) u64(value uint64) {
	var raw [8]byte
	binary.LittleEndian.PutUint64(raw[:], value)
	x.fixed(raw[:])
}

func (x *encoder) fixed(value []byte) {
	if x.err != nil {
		return
	}
	if len(value) > DefaultLimits().MaxInput-len(x.data) {
		x.err = ErrLimit
		return
	}
	x.data = append(x.data, value...)
}

func (x *encoder) bytes(value []byte) {
	if len(value) > 0xffffff {
		x.err = ErrLimit
		return
	}
	if len(value) < 254 {
		x.fixed([]byte{byte(len(value))})
	} else {
		x.fixed([]byte{254, byte(len(value)), byte(len(value) >> 8), byte(len(value) >> 16)})
	}
	x.fixed(value)
	for x.err == nil && len(x.data)&3 != 0 {
		x.fixed([]byte{0})
	}
}

type decoder struct {
	data     []byte
	pos      int
	depth    int
	limits   Limits
	borrowed bool
}

func (x *decoder) remaining() int {
	return len(x.data) - x.pos
}

func (x *decoder) u32() (uint32, error) {
	if x.remaining() < 4 {
		return 0, ErrCodec
	}
	value := binary.LittleEndian.Uint32(x.data[x.pos : x.pos+4])
	x.pos += 4
	return value, nil
}

func (x *decoder) u64() (uint64, error) {
	if x.remaining() < 8 {
		return 0, ErrCodec
	}
	value := binary.LittleEndian.Uint64(x.data[x.pos : x.pos+8])
	x.pos += 8
	return value, nil
}

func (x *decoder) bytes() ([]byte, error) {
	if x.remaining() < 1 {
		return nil, ErrCodec
	}
	first := int(x.data[x.pos])
	x.pos++
	length := first
	header := 1
	if first == 254 {
		if x.remaining() < 3 {
			return nil, ErrCodec
		}
		length = int(x.data[x.pos]) | int(x.data[x.pos+1])<<8 | int(x.data[x.pos+2])<<16
		x.pos += 3
		header = 4
	} else if first == 255 {
		return nil, ErrCodec
	}
	if length > x.limits.MaxBytes {
		return nil, ErrLimit
	}
	if x.remaining() < length {
		return nil, ErrCodec
	}
	value := x.data[x.pos : x.pos+length]
	x.pos += length
	padding := (4 - (length+header)&3) & 3
	if x.remaining() < padding {
		return nil, ErrCodec
	}
	for _, value := range x.data[x.pos : x.pos+padding] {
		if value != 0 {
			return nil, ErrCodec
		}
	}
	x.pos += padding
	return value, nil
}

func (x *decoder) fixed(length int) ([]byte, *Unknown, error) {
	if length < 0 || x.remaining() < length {
		return nil, nil, ErrCodec
	}
	value := x.data[x.pos : x.pos+length]
	x.pos += length
	if x.borrowed {
		return value, nil, nil
	}
	return append([]byte(nil), value...), nil, nil
}

func (x *decoder) enter() bool {
	if x.depth >= x.limits.MaxDepth {
		return false
	}
	x.depth++
	return true
}

func (x *decoder) leave() {
	x.depth--
}

func bareType(value string) string {
	if offset := strings.IndexByte(value, '?'); offset >= 0 {
		value = value[offset+1:]
	}
	value = strings.TrimPrefix(value, "!")
	value = strings.TrimPrefix(value, "%")
	return value
}

func optionalFlagName(value string) string {
	offset := strings.IndexByte(value, '.')
	if offset < 0 {
		return ""
	}
	return value[:offset]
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

func (s *Schema) bareDeclaration(typeName string) (Declaration, bool, error) {
	name := strings.TrimPrefix(typeName, "%")
	bare := name != typeName
	if !bare && !strings.HasPrefix(name, "!") {
		last := name[strings.LastIndexByte(name, '.')+1:]
		bare = len(last) > 0 && last[0] >= 'a' && last[0] <= 'z'
	}
	// Primitives and vectors are handled separately by encode/decodeType.
	switch name {
	case "int", "long", "double", "string", "bytes", "int128", "int256", "true":
		return Declaration{}, false, nil
	}
	if strings.HasPrefix(name, "vector<") || !bare {
		return Declaration{}, false, nil
	}
	if decl, ok := s.Declaration(name); ok && !decl.Function {
		return decl, true, nil
	}
	results := s.Result(name)
	if len(results) != 1 || results[0].Function {
		return Declaration{}, true, ErrSchema
	}
	return results[0], true, nil
}

func encodeFixed(out *encoder, value any, length int) error {
	data, ok := value.([]byte)
	if !ok || len(data) != length {
		return ErrCodec
	}
	out.fixed(data)
	return out.err
}

func signed32(value any) (int32, bool) {
	switch value := value.(type) {
	case int32:
		return value, true
	case int:
		if int64(value) >= math.MinInt32 && int64(value) <= math.MaxInt32 {
			return int32(value), true
		}
	}
	return 0, false
}

func signed64(value any) (int64, bool) {
	switch value := value.(type) {
	case int64:
		return value, true
	case int:
		return int64(value), true
	}
	return 0, false
}

func unsigned(value any) (uint32, bool) {
	switch value := value.(type) {
	case uint32:
		return value, true
	case int32:
		return uint32(value), true
	case int:
		if value >= 0 {
			return uint32(value), true
		}
	}
	return 0, false
}

func boolean(value any) bool {
	item, ok := value.(bool)
	return ok && item
}

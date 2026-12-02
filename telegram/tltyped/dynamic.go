package tltyped

import (
	"reflect"

	"github.com/i-execute/GTG/tl"
)

func (x *Registry) FromDynamic(value tl.Dynamic) (Value, error) {
	if x == nil {
		return nil, ErrCodec
	}
	item, ok := x.byName[value.Name]
	if !ok {
		return nil, ErrCodec
	}
	body := reflect.ValueOf(item.factory())
	if body.Kind() != reflect.Pointer || body.IsNil() || body.Elem().Kind() != reflect.Struct {
		return nil, ErrCodec
	}
	body = body.Elem()
	for _, field := range item.descriptor.Fields {
		source, ok := value.Fields[field.Name]
		if !ok {
			continue
		}
		target := body.Field(field.Index)
		converted, err := x.fromDynamic(source, target.Type())
		if err != nil {
			return nil, err
		}
		target.Set(converted)
	}
	return body.Addr().Interface().(Value), nil
}

func (x *Registry) ToDynamic(value Value) (tl.Dynamic, error) {
	if x == nil || value == nil {
		return tl.Dynamic{}, ErrCodec
	}
	item, ok := x.byID[value.TLID()]
	if !ok || value.TLName() != item.descriptor.Name {
		return tl.Dynamic{}, ErrCodec
	}
	body := reflect.ValueOf(value)
	if body.Kind() != reflect.Pointer || body.IsNil() || body.Elem().Kind() != reflect.Struct {
		return tl.Dynamic{}, ErrCodec
	}
	body = body.Elem()
	result := tl.Dynamic{Name: item.descriptor.Name, Fields: make(map[string]any, len(item.descriptor.Fields))}
	for _, field := range item.descriptor.Fields {
		source := body.Field(field.Index)
		if field.Flag >= 0 && !optionalPresent(baseType(field.Type), source) {
			continue
		}
		if baseType(field.Type) == "true" {
			if source.Bool() {
				result.Fields[field.Name] = true
			}
			continue
		}
		converted, err := x.toDynamic(source)
		if err != nil {
			return tl.Dynamic{}, err
		}
		result.Fields[field.Name] = converted
	}
	return result, nil
}

func (x *Registry) fromDynamic(source any, target reflect.Type) (reflect.Value, error) {
	switch target {
	case reflect.TypeOf(int32(0)):
		value, ok := source.(int32)
		if !ok {
			return reflect.Value{}, ErrCodec
		}
		return reflect.ValueOf(value), nil
	case reflect.TypeOf(uint32(0)):
		value, ok := source.(int32)
		if !ok {
			return reflect.Value{}, ErrCodec
		}
		return reflect.ValueOf(uint32(value)), nil
	case reflect.TypeOf(int64(0)):
		value, ok := source.(int64)
		if !ok {
			return reflect.Value{}, ErrCodec
		}
		return reflect.ValueOf(value), nil
	case reflect.TypeOf(float64(0)):
		value, ok := source.(float64)
		if !ok {
			return reflect.Value{}, ErrCodec
		}
		return reflect.ValueOf(value), nil
	case reflect.TypeOf(false):
		value, ok := source.(bool)
		if !ok {
			return reflect.Value{}, ErrCodec
		}
		return reflect.ValueOf(value), nil
	case reflect.TypeOf(String{}):
		value, ok := source.(string)
		if !ok {
			return reflect.Value{}, ErrCodec
		}
		return reflect.ValueOf(String([]byte(value))), nil
	case reflect.TypeOf(Bytes{}):
		value, ok := source.([]byte)
		if !ok {
			return reflect.Value{}, ErrCodec
		}
		return reflect.ValueOf(Bytes(value)), nil
	case reflect.TypeOf(Int128{}):
		value, ok := source.([]byte)
		if !ok || len(value) != 16 {
			return reflect.Value{}, ErrCodec
		}
		var result Int128
		copy(result[:], value)
		return reflect.ValueOf(result), nil
	case reflect.TypeOf(Int256{}):
		value, ok := source.([]byte)
		if !ok || len(value) != 32 {
			return reflect.Value{}, ErrCodec
		}
		var result Int256
		copy(result[:], value)
		return reflect.ValueOf(result), nil
	}
	if target.Kind() == reflect.Pointer {
		value, err := x.fromDynamic(source, target.Elem())
		if err != nil {
			return reflect.Value{}, err
		}
		pointer := reflect.New(target.Elem())
		pointer.Elem().Set(value)
		return pointer, nil
	}
	if target.Kind() == reflect.Slice {
		items, ok := source.([]any)
		if !ok {
			return reflect.Value{}, ErrCodec
		}
		result := reflect.MakeSlice(target, len(items), len(items))
		for index, item := range items {
			value, err := x.fromDynamic(item, target.Elem())
			if err != nil {
				return reflect.Value{}, err
			}
			result.Index(index).Set(value)
		}
		return result, nil
	}
	if target.Kind() == reflect.Interface && target == reflect.TypeOf((*Value)(nil)).Elem() {
		value, ok := source.(tl.Dynamic)
		if !ok {
			return reflect.Value{}, ErrCodec
		}
		converted, err := x.FromDynamic(value)
		if err != nil {
			return reflect.Value{}, err
		}
		return reflect.ValueOf(converted), nil
	}
	return reflect.Value{}, ErrCodec
}

func (x *Registry) toDynamic(source reflect.Value) (any, error) {
	if source.Kind() == reflect.Pointer {
		if source.IsNil() {
			return nil, ErrCodec
		}
		return x.toDynamic(source.Elem())
	}
	switch source.Type() {
	case reflect.TypeOf(int32(0)), reflect.TypeOf(int64(0)), reflect.TypeOf(float64(0)):
		return source.Interface(), nil
	case reflect.TypeOf(uint32(0)):
		return int32(source.Uint()), nil
	case reflect.TypeOf(String{}):
		return string(source.Interface().(String)), nil
	case reflect.TypeOf(Bytes{}):
		return []byte(source.Interface().(Bytes)), nil
	case reflect.TypeOf(Int128{}):
		value := source.Interface().(Int128)
		return append([]byte(nil), value[:]...), nil
	case reflect.TypeOf(Int256{}):
		value := source.Interface().(Int256)
		return append([]byte(nil), value[:]...), nil
	}
	if source.Kind() == reflect.Slice {
		result := make([]any, source.Len())
		for index := 0; index < source.Len(); index++ {
			value, err := x.toDynamic(source.Index(index))
			if err != nil {
				return nil, err
			}
			result[index] = value
		}
		return result, nil
	}
	if source.Kind() == reflect.Interface && !source.IsNil() {
		value, ok := source.Interface().(Value)
		if !ok {
			return nil, ErrCodec
		}
		return x.ToDynamic(value)
	}
	return nil, ErrCodec
}

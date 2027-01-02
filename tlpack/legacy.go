package tlpack

import "github.com/i-execute/GTG/tl"

func FromDynamic(reg *Registry, value tl.Dynamic) (*Object, error) {
	if reg == nil {
		return nil, ErrRegistry
	}
	plan, ok := reg.PlanByName(value.Name)
	if !ok {
		return nil, ErrSchema
	}
	return dynamicObject(reg, plan, value)
}

func dynamicObject(reg *Registry, plan *Plan, value tl.Dynamic) (*Object, error) {
	obj := NewObject(plan)
	for name, field := range value.Fields {
		converted, err := dynamicValue(reg, field)
		if err != nil {
			return nil, err
		}
		if converted.Kind() == KindInvalid {
			continue
		}
		if !obj.Set(name, converted) {
			return nil, ErrSchema
		}
	}
	return obj, nil
}

func dynamicValue(reg *Registry, value any) (Value, error) {
	switch value := value.(type) {
	case tl.Dynamic:
		if value.Name == "" {
			return Value{}, nil
		}
		plan, ok := reg.PlanByName(value.Name)
		if !ok {
			return Value{}, ErrSchema
		}
		obj, err := dynamicObject(reg, plan, value)
		if err != nil {
			return Value{}, err
		}
		return VObject(obj), nil
	case []any:
		list := make([]Value, 0, len(value))
		for _, item := range value {
			converted, err := dynamicValue(reg, item)
			if err != nil {
				return Value{}, err
			}
			list = append(list, converted)
		}
		return VList(list), nil
	case int:
		return VInt32(int32(value)), nil
	case int32:
		return VInt32(value), nil
	case int64:
		return VInt64(value), nil
	case float64:
		return VFloat64(value), nil
	case string:
		return VString(value), nil
	case []byte:
		return VBytes(append([]byte(nil), value...)), nil
	case bool:
		if value {
			return VTrue(), nil
		}
		return Value{}, nil
	case nil:
		return Value{}, nil
	}
	return Value{}, ErrCodec
}

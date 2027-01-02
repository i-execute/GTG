package views

import "github.com/i-execute/GTG/tlpack"

func resultIs(obj *tlpack.Object, result string) bool {
	if obj == nil {
		return false
	}
	plan := obj.Plan()
	return plan != nil && plan.Result == result
}

func nameIs(obj *tlpack.Object, name string) bool {
	if obj == nil {
		return false
	}
	plan := obj.Plan()
	return plan != nil && plan.Name == name
}

func optInt32(obj *tlpack.Object, name string) (int32, bool) {
	value, ok := obj.Field(name)
	if !ok {
		return 0, false
	}
	return value.Int32()
}

func optInt64(obj *tlpack.Object, name string) (int64, bool) {
	value, ok := obj.Field(name)
	if !ok {
		return 0, false
	}
	return value.Int64()
}

func optString(obj *tlpack.Object, name string) (string, bool) {
	value, ok := obj.Field(name)
	if !ok {
		return "", false
	}
	return value.String()
}

func optBytes(obj *tlpack.Object, name string) ([]byte, bool) {
	value, ok := obj.Field(name)
	if !ok {
		return nil, false
	}
	return value.Bytes()
}

func optBool(obj *tlpack.Object, name string) bool {
	value, ok := obj.Field(name)
	if !ok {
		return false
	}
	flag, ok := value.True()
	return ok && flag
}

func optObject(obj *tlpack.Object, name string) *tlpack.Object {
	value, ok := obj.Field(name)
	if !ok {
		return nil
	}
	nested, ok := value.Object()
	if !ok {
		return nil
	}
	return nested
}

func optList(obj *tlpack.Object, name string) ([]tlpack.Value, bool) {
	value, ok := obj.Field(name)
	if !ok {
		return nil, false
	}
	return value.List()
}

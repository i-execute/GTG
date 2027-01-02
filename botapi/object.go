package botapi

import (
	"bytes"
	"encoding/json"
)

func isNullJSON(value []byte) bool      { return bytes.Equal(bytes.TrimSpace(value), []byte("null")) }
func validUpdateEnvelope(o Object) bool { n, ok := o.Int64("update_id"); return ok && n >= 0 }

type Object map[string]json.RawMessage

func (x Object) Clone() Object {
	result := make(Object, len(x))
	for key, value := range x {
		result[key] = append(json.RawMessage(nil), value...)
	}
	return result
}

func (x Object) Raw(name string) (json.RawMessage, bool) {
	value, ok := x[name]
	return append(json.RawMessage(nil), value...), ok
}

func (x Object) String(name string) (string, bool) {
	value, ok := x[name]
	if !ok || isNullJSON(value) {
		return "", false
	}
	var result string
	if json.Unmarshal(value, &result) != nil {
		return "", false
	}
	return result, true
}

func (x Object) Int64(name string) (int64, bool) {
	value, ok := x[name]
	if !ok || isNullJSON(value) {
		return 0, false
	}
	var result int64
	if json.Unmarshal(value, &result) != nil {
		return 0, false
	}
	return result, true
}

func (x Object) Bool(name string) (bool, bool) {
	value, ok := x[name]
	if !ok || isNullJSON(value) {
		return false, false
	}
	var result bool
	if json.Unmarshal(value, &result) != nil {
		return false, false
	}
	return result, true
}

func (x Object) Object(name string) (Object, bool) {
	value, ok := x[name]
	if !ok || isNullJSON(value) {
		return nil, false
	}
	var result Object
	if json.Unmarshal(value, &result) != nil {
		return nil, false
	}
	return result, true
}

func (x Object) Array(name string) ([]json.RawMessage, bool) {
	value, ok := x[name]
	if !ok || isNullJSON(value) {
		return nil, false
	}
	var result []json.RawMessage
	if json.Unmarshal(value, &result) != nil {
		return nil, false
	}
	return result, true
}

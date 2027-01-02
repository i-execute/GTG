package botapi

import (
	"encoding/json"
	"errors"
)

var errUnionDepth = errors.New("bot api: typed union nesting exceeds 256")

func boundedUnion(raw []byte) bool {
	if len(raw) <= 256 {
		return true
	}
	depth := 0
	for i := 0; i < len(raw); i++ {
		switch raw[i] {
		case '"':
			for i++; i < len(raw); i++ {
				if raw[i] == '\\' {
					i++
					continue
				}
				if raw[i] == '"' {
					break
				}
			}
		case '{', '[':
			depth++
			if depth > 256 {
				return false
			}
		case '}', ']':
			depth--
		}
	}
	return true
}

func decodeObjectUnion[V any](raw json.RawMessage, decode func(Object) V) (V, error) {
	var zero V
	if isNullJSON(raw) {
		return zero, nil
	}
	if !boundedUnion(raw) {
		return zero, errUnionDepth
	}
	var obj Object
	if err := json.Unmarshal(raw, &obj); err != nil {
		return zero, err
	}
	return decode(obj), nil
}

func decodeObjectUnions[V any](raw json.RawMessage, decode func(Object) V) ([]V, error) {
	if isNullJSON(raw) {
		return nil, nil
	}
	if !boundedUnion(raw) {
		return nil, errUnionDepth
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	result := make([]V, len(items))
	for i, r := range items {
		v, err := decodeObjectUnion(r, decode)
		if err != nil {
			return nil, err
		}
		result[i] = v
	}
	return result, nil
}

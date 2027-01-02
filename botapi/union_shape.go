package botapi

import "slices"

type unionShape struct{ required, incompatible, truth []string }

func selectUnionShape(value Object, candidates ...unionShape) int {
	matches := func(shape unionShape) bool {
		for _, k := range shape.incompatible {
			if _, present := value[k]; present {
				return false
			}
		}
		for _, k := range shape.truth {
			if b, ok := value.Bool(k); !ok || !b {
				return false
			}
		}
		for _, k := range shape.required {
			v, ok := value[k]
			if !ok || isNullJSON(v) {
				return false
			}
		}
		return true
	}
	dominant := -1
	for i, keys := range candidates {
		if !matches(keys) {
			continue
		}
		if dominant < 0 || len(keys.required) > len(candidates[dominant].required) {
			dominant = i
		}
	}
	if dominant < 0 {
		return -1
	}
	chosen := candidates[dominant].required
	for j, other := range candidates {
		if j == dominant || !matches(other) {
			continue
		}
		if len(other.required) >= len(chosen) {
			return -1
		}
		for _, k := range other.required {
			if !slices.Contains(chosen, k) {
				return -1
			}
		}
	}
	return dominant
}

package botapi

import (
	"sort"
	"sync/atomic"
)

type FieldInfo struct {
	Name     string
	Type     string
	Optional bool
}

type TypeInfo struct {
	Name     string
	Fields   []FieldInfo
	Variants []string
}

type MethodInfo struct {
	Name       string
	Parameters []FieldInfo
}

type catalogState struct {
	types   []TypeInfo
	methods []MethodInfo
}

var catalog atomic.Pointer[catalogState]

func init() {
	catalog.Store(&catalogState{types: generatedTypes, methods: generatedMethods})
}

func Types() []TypeInfo {
	result := append([]TypeInfo(nil), catalog.Load().types...)
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result
}

func Methods() []MethodInfo {
	result := append([]MethodInfo(nil), catalog.Load().methods...)
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result
}

func Type(name string) (TypeInfo, bool) {
	for _, value := range catalog.Load().types {
		if value.Name == name {
			value.Fields = append([]FieldInfo(nil), value.Fields...)
			value.Variants = append([]string(nil), value.Variants...)
			return value, true
		}
	}
	return TypeInfo{}, false
}

func Method(name string) (MethodInfo, bool) {
	for _, value := range catalog.Load().methods {
		if value.Name == name {
			value.Parameters = append([]FieldInfo(nil), value.Parameters...)
			return value, true
		}
	}
	return MethodInfo{}, false
}

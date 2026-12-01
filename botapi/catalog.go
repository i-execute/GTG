package botapi

import "sort"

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

func Types() []TypeInfo {
	result := append([]TypeInfo(nil), generatedTypes...)
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result
}

func Methods() []MethodInfo {
	result := append([]MethodInfo(nil), generatedMethods...)
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result
}

func Type(name string) (TypeInfo, bool) {
	for _, value := range generatedTypes {
		if value.Name == name {
			value.Fields = append([]FieldInfo(nil), value.Fields...)
			value.Variants = append([]string(nil), value.Variants...)
			return value, true
		}
	}
	return TypeInfo{}, false
}

func Method(name string) (MethodInfo, bool) {
	for _, value := range generatedMethods {
		if value.Name == name {
			value.Parameters = append([]FieldInfo(nil), value.Parameters...)
			return value, true
		}
	}
	return MethodInfo{}, false
}

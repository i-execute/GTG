package botapi

import (
	"cmp"
	"slices"
	"sync/atomic"

	"github.com/i-execute/GTG/internal/botdocs"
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

type catalogMember struct {
	method bool
	owner  string
	name   string
}

type catalogState struct {
	generation  uint64
	meta        CatalogMetadata
	types       []TypeInfo
	methods     []MethodInfo
	typeIndex   map[string]int
	methodIndex map[string]int
	variants    map[catalogMember]string
}

var catalog atomic.Pointer[catalogState]
var catalogTicket atomic.Uint64

func newCatalogState(generation uint64, meta CatalogMetadata, types []TypeInfo, methods []MethodInfo, variants map[catalogMember]string) *catalogState {
	slices.SortFunc(types, func(a, b TypeInfo) int { return cmp.Compare(a.Name, b.Name) })
	slices.SortFunc(methods, func(a, b MethodInfo) int { return cmp.Compare(a.Name, b.Name) })
	s := &catalogState{generation: generation, meta: meta, types: types, methods: methods, typeIndex: make(map[string]int, len(types)), methodIndex: make(map[string]int, len(methods)), variants: variants}
	for i, x := range types {
		s.typeIndex[x.Name] = i
	}
	for i, x := range methods {
		s.methodIndex[x.Name] = i
	}
	return s
}

func init() {
	catalog.Store(newCatalogState(0, CatalogMetadata{SourceURL: botdocs.SourceURL, Digest: GeneratedSchemaDigest, Revision: GeneratedSchemaRevision, Types: len(generatedTypes), Methods: len(generatedMethods)}, generatedTypes, generatedMethods, generatedMemberVariants))
}

func Types() []TypeInfo {
	result := append([]TypeInfo(nil), catalog.Load().types...)
	for i := range result {
		result[i].Fields = append([]FieldInfo(nil), result[i].Fields...)
		result[i].Variants = append([]string(nil), result[i].Variants...)
	}
	return result
}

func Methods() []MethodInfo {
	result := append([]MethodInfo(nil), catalog.Load().methods...)
	for i := range result {
		result[i].Parameters = append([]FieldInfo(nil), result[i].Parameters...)
	}
	return result
}

func Type(name string) (TypeInfo, bool) {
	s := catalog.Load()
	i, ok := s.typeIndex[name]
	if !ok {
		return TypeInfo{}, false
	}
	v := s.types[i]
	v.Fields = append([]FieldInfo(nil), v.Fields...)
	v.Variants = append([]string(nil), v.Variants...)
	return v, true
}

func Method(name string) (MethodInfo, bool) {
	s := catalog.Load()
	i, ok := s.methodIndex[name]
	if !ok {
		return MethodInfo{}, false
	}
	v := s.methods[i]
	v.Parameters = append([]FieldInfo(nil), v.Parameters...)
	return v, true
}

func TypeField(typeName, fieldName string) (CatalogFieldSpec, bool) {
	state := catalog.Load()
	i, ok := state.typeIndex[typeName]
	if !ok {
		return CatalogFieldSpec{}, false
	}
	return state.member(catalogMember{owner: typeName, name: fieldName}, state.types[i].Fields)
}

func MethodParameter(methodName, parameterName string) (CatalogFieldSpec, bool) {
	state := catalog.Load()
	i, ok := state.methodIndex[methodName]
	if !ok {
		return CatalogFieldSpec{}, false
	}
	return state.member(catalogMember{method: true, owner: methodName, name: parameterName}, state.methods[i].Parameters)
}

func (s *catalogState) member(key catalogMember, fields []FieldInfo) (CatalogFieldSpec, bool) {
	for _, f := range fields {
		if f.Name == key.name {
			return CatalogFieldSpec{Name: f.Name, Type: f.Type, Optional: f.Optional, Variant: s.variants[key]}, true
		}
	}
	return CatalogFieldSpec{}, false
}

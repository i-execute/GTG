package schema

import (
	"fmt"
	"sort"

	"github.com/i-execute/GTG/tl"
)

func Merge(cache, builtin *tl.Schema) (*tl.Schema, error) {
	if builtin == nil {
		return nil, fmt.Errorf("%w: missing builtin schema", ErrValidate)
	}
	if cache == nil {
		return builtin, nil
	}
	merged := make(map[string]tl.Declaration, builtin.Len()+cache.Len())
	byID := make(map[uint32]string, max(builtin.Len(), cache.Len()))
	for _, declaration := range builtin.Declarations() {
		merged[declaration.Name] = declaration
		byID[declaration.Constructor] = declaration.Name
	}
	for _, declaration := range cache.Declarations() {
		if previous, ok := merged[declaration.Name]; ok && previous.Constructor != declaration.Constructor {
			delete(byID, previous.Constructor)
		}
		if owner, ok := byID[declaration.Constructor]; ok && owner != declaration.Name {
			delete(merged, owner)
		}
		merged[declaration.Name] = declaration
		byID[declaration.Constructor] = declaration.Name
	}
	declarations := make([]tl.Declaration, 0, len(merged))
	for _, declaration := range merged {
		declarations = append(declarations, declaration)
	}
	sort.Slice(declarations, func(left, right int) bool {
		return declarations[left].Name < declarations[right].Name
	})
	return tl.Build(declarations)
}

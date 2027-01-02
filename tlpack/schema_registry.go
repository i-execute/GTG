package tlpack

import (
	"fmt"
	"weak"

	"github.com/i-execute/GTG/tl"
)

// RegistryForSchema returns the checked compiled registry for a schema. A
// separately compiled candidate is accepted only if its complete layouts agree.
// The source hint does not keep otherwise unused schema metadata alive.
func RegistryForSchema(s *tl.Schema, candidate *Registry) (*Registry, error) {
	if s == nil {
		return nil, ErrSchema
	}
	if candidate != nil && candidate.source.Value() == s {
		return candidate, nil
	}
	expected, e := Compile(s.Declarations())
	if e != nil {
		return nil, e
	}
	if candidate != nil {
		if expected.Len() != candidate.Len() {
			return nil, fmt.Errorf("%w: registry declaration count differs", ErrSchema)
		}
		for _, plan := range expected.plans {
			got, ok := candidate.Plan(plan.Constructor)
			if !ok || !plan.sameDeclaration(got) {
				return nil, fmt.Errorf("%w: registry layout differs for %s#%08x", ErrSchema, plan.Name, plan.Constructor)
			}
		}
		return candidate, nil
	}
	expected.source = weak.Make(s)
	return expected, nil
}

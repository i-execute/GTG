package botapi

import (
	"slices"
	"testing"
)

func BenchmarkCatalogLookup(b *testing.B) {
	state := catalog.Load()
	types := make([]string, len(state.types))
	for i, t := range state.types {
		types[i] = t.Name
	}
	methods := make([]string, len(state.methods))
	for i, m := range state.methods {
		methods[i] = m.Name
	}
	slices.Sort(types)
	slices.Sort(methods)
	for _, c := range []struct {
		name   string
		lookup func(string) bool
		keys   []string
	}{
		{"method", func(k string) bool { _, ok := Method(k); return ok }, methods},
		{"type", func(k string) bool { _, ok := Type(k); return ok }, types},
	} {
		b.Run(c.name+"/hit", func(b *testing.B) {
			i := 0
			for b.Loop() {
				if !c.lookup(c.keys[i]) {
					b.Fatal("missing", c.keys[i])
				}
				i++
				if i == len(c.keys) {
					i = 0
				}
			}
		})
		b.Run(c.name+"/miss", func(b *testing.B) {
			for b.Loop() {
				if c.lookup("notInCatalog") {
					b.Fatal("unexpected hit")
				}
			}
		})
	}
}

func TestCatalogOrdersUnsortedInputWithoutMutatingCaller(t *testing.T) {
	old := catalog.Load()
	defer catalog.Store(old)
	spec := savedCatalog()
	spec.Methods = []CatalogMethodSpec{{Name: "zLast"}, {Name: "aFirst"}}
	spec.Types = []CatalogTypeSpec{{Name: "Zed"}, {Name: "Alpha"}}
	if err := ApplySpec(spec); err != nil {
		t.Fatal(err)
	}
	if got := Types(); len(got) != 2 || got[0].Name != "Alpha" || got[1].Name != "Zed" {
		t.Fatal(got)
	}
	if got := Methods(); len(got) != 2 || got[0].Name != "aFirst" || got[1].Name != "zLast" {
		t.Fatal(got)
	}
	if _, ok := Type("Zed"); !ok {
		t.Fatal("missing Zed")
	}
	if _, ok := Method("aFirst"); !ok {
		t.Fatal("missing aFirst")
	}
	if _, ok := Method("zLast"); !ok {
		t.Fatal("missing zLast")
	}
	if _, ok := Method("stale"); ok {
		t.Fatal("old index leaked")
	}
	if spec.Methods[0].Name != "zLast" || spec.Types[0].Name != "Zed" {
		t.Fatal("caller-owned slices were modified")
	}
}

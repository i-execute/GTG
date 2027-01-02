package botapi

import (
	"bytes"
	"encoding/json"
	"strings"
	"sync"
	"testing"
)

func savedCatalog() CatalogSpec {
	return CatalogSpec{SourceURL: "https://core.telegram.org/bots/api", Digest: strings.Repeat("a", 64), Revision: "local-revision", Types: []CatalogTypeSpec{{Name: "Item", Fields: []CatalogFieldSpec{{Name: "title", Type: "String"}}}, {Name: "Items", Variants: []string{"Item"}}}, Methods: []CatalogMethodSpec{{Name: "readItem", Parameters: []CatalogFieldSpec{{Name: "which", Type: "String"}}}}}
}
func TestSavedCatalogOwnershipAndRollback(t *testing.T) {
	old := catalog.Load()
	defer catalog.Store(old)
	spec := savedCatalog()
	raw, _ := json.Marshal(spec)
	if err := ApplyCatalogJSON(bytes.NewReader(raw)); err != nil {
		t.Fatal(err)
	}
	meta := CatalogInfo()
	if meta.Digest != spec.Digest || meta.Types != 2 || meta.Methods != 1 {
		t.Fatal(meta)
	}
	for _, v := range Types() {
		if len(v.Variants) > 0 {
			v.Variants[0] = "wrong"
		}
		if len(v.Fields) > 0 {
			v.Fields[0].Name = "wrong"
		}
	}
	for _, v := range Methods() {
		v.Parameters[0].Name = "wrong"
	}
	item, _ := Type("Item")
	items, _ := Type("Items")
	method, _ := Method("readItem")
	if item.Fields[0].Name != "title" || items.Variants[0] != "Item" || method.Parameters[0].Name != "which" {
		t.Fatal("external slice aliases current catalog")
	}
	for _, bad := range []func(*CatalogSpec){func(s *CatalogSpec) { s.Digest = strings.Repeat("z", 64) }, func(s *CatalogSpec) { s.Types[0].Fields = append(s.Types[0].Fields, s.Types[0].Fields[0]) }, func(s *CatalogSpec) { s.Types[1].Variants = []string{"Missing"} }, func(s *CatalogSpec) { s.Types[0].Fields[0].Type = " " }, func(s *CatalogSpec) { s.Methods[0].Parameters[0].Name = "0x" }, func(s *CatalogSpec) { s.Methods = append(s.Methods, s.Methods[0]) }} {
		s := savedCatalog()
		bad(&s)
		b, _ := json.Marshal(s)
		if err := ApplyCatalogJSON(bytes.NewReader(b)); err == nil {
			t.Fatal("bad input accepted")
		}
		if CatalogInfo() != meta {
			t.Fatal("failed update changed metadata")
		}
	}
	for _, b := range [][]byte{append(append([]byte(nil), raw...), []byte("{}")...), bytes.Repeat([]byte(" "), (8<<20)+1)} {
		if err := ApplyCatalogJSON(bytes.NewReader(b)); err == nil {
			t.Fatal("oversized or trailing input accepted")
		}
	}
	if err := ApplyCatalogJSON(nil); err == nil {
		t.Fatal("nil reader accepted")
	}
	if err := ApplySpec(spec); err != nil {
		t.Fatal(err)
	}
	spec.Methods[0].Parameters[0].Name = "wrong"
	m, _ := Method("readItem")
	if m.Parameters[0].Name != "which" {
		t.Fatal("input alias")
	}
}

func TestConcurrentCatalogReadersOwnNestedData(t *testing.T) {
	old := catalog.Load()
	defer catalog.Store(old)
	sample := savedCatalog()
	if err := ApplySpec(sample); err != nil {
		t.Fatal(err)
	}
	var w sync.WaitGroup
	for range 3 {
		w.Go(func() {
			for range 100 {
				for _, v := range Types() {
					if len(v.Fields) > 0 {
						v.Fields[0].Type = "changed"
					}
				}
				for _, m := range Methods() {
					if len(m.Parameters) > 0 {
						m.Parameters[0].Name = "changed"
					}
				}
			}
		})
	}
	for range 100 {
		if err := ApplySpec(sample); err != nil {
			t.Fatal(err)
		}
	}
	w.Wait()
	v, _ := Type("Item")
	if v.Fields[0].Type != "String" {
		t.Fatal("mutation escaped")
	}
}

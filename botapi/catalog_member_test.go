package botapi

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func TestCatalogMemberMetadataFromOfficialSource(t *testing.T) {
	raw, err := os.ReadFile("spec.json")
	if err != nil {
		t.Fatal(err)
	}
	var official CatalogSpec
	if err := json.Unmarshal(raw, &official); err != nil {
		t.Fatal(err)
	}
	previous := catalog.Load()
	defer catalog.Store(previous)
	check := func() {
		t.Helper()
		for _, typ := range official.Types {
			for _, f := range typ.Fields {
				if v, ok := TypeField(typ.Name, f.Name); !ok || v != f {
					t.Fatalf("%s.%s: got %+v, want %+v", typ.Name, f.Name, v, f)
				}
			}
		}
		for _, method := range official.Methods {
			for _, p := range method.Parameters {
				if v, ok := MethodParameter(method.Name, p.Name); !ok || v != p {
					t.Fatalf("%s.%s: got %+v, want %+v", method.Name, p.Name, v, p)
				}
			}
		}
	}
	check()
	if err := ApplyCatalogJSON(bytes.NewReader(raw)); err != nil {
		t.Fatal(err)
	}
	check()
}

func TestCatalogDynamicMemberRollbackAndOwnership(t *testing.T) {
	previous := catalog.Load()
	defer catalog.Store(previous)
	s := savedCatalog()
	s.Types[0].Name = "Item"
	s.Methods[0].Name = "Item"
	s.Types[0].Fields[0] = CatalogFieldSpec{Name: "kind", Type: "String", Variant: "new-wire-tag"}
	s.Methods[0].Parameters[0] = CatalogFieldSpec{Name: "kind", Type: "String", Optional: true, Variant: "request-tag"}
	if err := ApplySpec(s); err != nil {
		t.Fatal(err)
	}
	s.Types[0].Fields[0].Variant = "external-mutation"
	s.Types[1].Variants = []string{"removed"}
	if err := ApplySpec(s); err == nil {
		t.Fatal("dangling variant was accepted")
	}
	got, ok := TypeField("Item", "kind")
	if !ok || got.Variant != "new-wire-tag" {
		t.Fatal(got, ok)
	}
	param, ok := MethodParameter("Item", "kind")
	if !ok || param.Variant != "request-tag" || !param.Optional {
		t.Fatal(param, ok)
	}
	for _, missing := range [][2]string{{"missing", "kind"}, {"Item", "missing"}} {
		if _, ok := TypeField(missing[0], missing[1]); ok {
			t.Fatal(missing)
		}
		if _, ok := MethodParameter(missing[0], missing[1]); ok {
			t.Fatal(missing)
		}
	}
	if err := ApplySpec(savedCatalog()); err != nil {
		t.Fatal(err)
	}
	if _, ok := TypeField("Item", "kind"); ok {
		t.Fatal("previous tag leaked into new catalog")
	}
}

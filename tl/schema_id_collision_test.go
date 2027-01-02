package tl

import "testing"

func TestRejectAmbiguousWireIDButAllowTrueWrapperPrefix(t *testing.T) {
	const full = "wrap#12345678 {X:Type} field:string query:!X = X;"
	const short = "wrapPrefix#12345678 field:string = Error;"
	for _, tc := range []struct {
		name, decls string
		good        bool
	}{
		{"official forward prefix", short + "\n" + full, true},
		{"official reverse prefix", full + "\n" + short, true},
		{"unrelated different names", "other#12345678 id:long = Node;\nanother#12345678 value:long = Node;", false},
		{"wrong prefix fields", "wrapPrefix#12345678 id:long = Error;\n" + full, false},
		{"prefix with unrelated result", "wrapPrefix#12345678 field:string = Something;\n" + full, false},
		{"same name conflicting fields", "other#12345678 id:long = Node;\nother#12345678 value:string = Node;", false},
		{"cross section mismatch", "---types---\nwrapPrefix#12345678 field:string = Error;\n---functions---\n" + full, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ds, e := ParseDeclarations("---functions---\n" + tc.decls)
			if tc.good {
				if e != nil || len(ds) != 1 || ds[0].Name != "wrap" {
					t.Fatal(ds, e)
				}
			} else if e == nil {
				t.Fatalf("accepted conflicting definitions: %+v", ds)
			}
		})
	}
}

package tlparse

import "testing"

func TestUnicodeFieldSeparators(t *testing.T) {
	for _, sep := range []string{"\u00a0", "\u2003", "\t\u00a0 "} {
		decls, err := ParseString("sample#123" + sep + "a:int" + sep + "b:int = Sample;")
		if err != nil || len(decls) != 1 || len(decls[0].Fields) != 2 || decls[0].Fields[1].Name != "b" {
			t.Fatalf("separator %q: %#v %v", sep, decls, err)
		}
	}
}

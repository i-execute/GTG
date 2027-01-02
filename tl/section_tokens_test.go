package tl

import "testing"

func TestCompactAndSpacedSectionsMatchTDLib(t *testing.T) {
	for _, src := range []string{
		"int ? = Int; intPart value:int=IntPart; ---functions--- readInt part:IntPart=Int; ---types--- customPair (a b:int)=CustomPair; ---functions--- readPair=CustomPair;",
		"int ? = Int; intPart value:int=IntPart; --- /* first */ functions --- readInt part:IntPart=Int; --- types\n---customPair (a b:int)=CustomPair; --- // group follows\n functions ---readPair=CustomPair;",
	} {
		s, err := ParseSchema([]byte(src))
		if err != nil {
			t.Fatal(err)
		}
		for n, v := range map[string]struct {
			id uint32
			fn bool
		}{"intPart": {0xefc66b96, false}, "readInt": {0x2f7a38e2, true}, "customPair": {0xefc2cc90, false}, "readPair": {0x61f4957a, true}} {
			d, ok := s.Declaration(n)
			if !ok || d.Constructor != v.id || d.Function != v.fn {
				t.Fatalf("%q: %#v", n, d)
			}
		}
	}
	for _, src := range []string{"ok#1=One;---types", "ok#1=One; --- unknown --- foo#2=Foo;", "ok#1=One ---functions--- foo#2=Foo;"} {
		if _, e := ParseSchema([]byte(src)); e == nil {
			t.Fatalf("invalid section accepted: %s", src)
		}
	}
}

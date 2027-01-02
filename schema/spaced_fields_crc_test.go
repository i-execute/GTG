package schema

import "testing"

func TestSpacedTLCRCUsesCanonicalNamesAndTypes(t *testing.T) {
	src := []byte("pair#608ef8f0 a : int = Pair; opt#ce86eb1e flags : # x : flags . 0 ? int = Opt; nested#6bb795f9 m : Vector < Vector < int > > v : int = Nested; many#341420fd (a b : Vector < int >) = Many; ---functions--- wrap#4a73911e { X : Type } body : ! X = X;")
	r := CheckCRC(src)
	canonical := CheckCRC([]byte("pair#608ef8f0 a:int = Pair; opt#ce86eb1e flags:# x:flags.0?int = Opt; nested#6bb795f9 m:Vector<Vector<int>> v:int = Nested; many#341420fd a:Vector<int> b:Vector<int> = Many; ---functions--- wrap#4a73911e {X:Type} body:!X = X;"))
	if r.Total != 5 || r.Matches < 4 || r != canonical {
		t.Fatalf("%+v", r)
	}
}

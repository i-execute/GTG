package schema

import "testing"

func TestGroupedFieldsCRCMatchesExpandedWireLayout(t *testing.T) {
	src := []byte("inputPair#c7ebeec0 (x y:int) = InputPair;\ncustomTriplet#b91bbef8 (a b c:long) single:string = Triplet;")
	r := CheckCRC(src)
	if r.Total != 2 || r.Matches != 2 {
		t.Fatalf("%+v", r)
	}
}

package tltext

import (
	"strings"
	"testing"
)

func TestVectorApplicationEquivalentForms(t *testing.T) {
	for in, want := range map[string]string{
		"f x:(Vector int) = Vector int;":                           "f x:Vector<int> = Vector<int>;",
		"f x:(Vector<int>) = (Vector<Vector<int>>);":               "f x:Vector<int> = Vector<Vector<int>>;",
		"f x:flags.0?(Vector (vector b.T)) = vector (Vector a.B);": "f x:flags.0?Vector<vector<b.T>> = vector<Vector<a.B>>;",
		"f x:(Vector<int>) y:(vector long) = T;":                   "f x:Vector<int> y:vector<long> = T;",
		"vector#1cb5c415 {t:Type} # [ t ] = Vector t;":             "vector#1cb5c415 {t:Type} # [ t ] = Vector t;",
	} {
		r := New(in)
		got, _, ok := r.Next()
		if !ok || got != want {
			t.Errorf("%s: %q, want %q (%v)", in, got, want, r.Err())
		}
	}
	for _, bad := range []string{"f x:(Vector int = T;", "f x:(Vector int extra) = T;", "f = Vector (Vector int;", "f = Vector int spare;", "f x:(Vector " + strings.Repeat("(", 66) + "int" + strings.Repeat(")", 66) + ") = T;"} {
		r := New(bad)
		if _, _, ok := r.Next(); ok || r.Err() == nil {
			t.Errorf("accepted: %s", bad)
		}
	}
}

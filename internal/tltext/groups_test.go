package tltext

import (
	"strings"
	"testing"
)

func TestGroupedFieldBoundaries(t *testing.T) {
	for _, s := range []string{"pair () = Pair;", "pair (:int) = Pair;", "pair (x y:) = Pair;", "pair (x y:int = Pair;", "pair ((x y):int) = Pair;", "pair (x y:flags.0?int) = Pair;", "pair (x.x y:int) = Pair;", "pair (x y:long int) = Pair;", "pair (x y:Vector<int> z:int) = Pair;"} {
		p := New(s)
		if _, _, ok := p.Next(); ok || p.Err() == nil {
			t.Errorf("accepted invalid field group %q", s)
		}
	}
	src := "\n// full-line comment\n---functions---\nthings.send\n (a /* type shared */ b : int) = Pair;"
	p := New(src)
	if got, _, ok := p.Next(); !ok || got != "---functions---" {
		t.Fatal(got, p.Err())
	}
	got, line, ok := p.Next()
	if !ok || line != 4 || strings.Join(strings.Fields(got), " ") != "things.send a:int b:int = Pair;" {
		t.Fatal(got, line, p.Err())
	}
	names := strings.Repeat("x ", 1024)
	if _, err := expandedFields("pair ("+names+":"+strings.Repeat("A", groupBudget/1024+1)+") = Pair;", groupBudget); err == nil {
		t.Fatal("unbounded output expansion")
	}
}

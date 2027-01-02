package tlpack

import (
	"errors"
	"testing"
)

func TestGenericMethodResult(t *testing.T) {
	reg := compileText(t, `---functions---
wrap#11223301 {X:Type} query:!X = X;
outer#11223302 {Y:Type} query:!Y = Vector<Y>;
fetch#11223303 = Vector<long>;
count#11223304 = int;
`)
	newObject := func(name string) *Object { p, _ := reg.PlanByName(name); return NewObject(p) }
	query := newObject("fetch")
	for i := 0; i < 10; i++ {
		wrap := newObject("wrap")
		wrap.Set("query", VObject(query))
		query = wrap
	}
	if result, err := query.ResultType(); err != nil || result != "Vector<long>" {
		t.Fatal("nested vector binding", result, err)
	}
	outer := newObject("outer")
	outer.Set("query", VObject(query))
	if result, err := outer.ResultType(); err != nil || result != "Vector<Vector<long>>" {
		t.Fatal("vector expression binding", result, err)
	}
	query.Set("query", VObject(newObject("count")))
	if result, err := query.ResultType(); err != nil || result != "int" {
		t.Fatal("scalar binding", result, err)
	}
	query.Set("query", VObject(query))
	if _, err := query.ResultType(); !errors.Is(err, ErrLimit) {
		t.Fatal("cyclic query accepted", err)
	}
	if _, err := newObject("wrap").ResultType(); err == nil {
		t.Fatal("missing query accepted")
	}
}

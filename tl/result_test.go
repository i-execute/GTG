package tl_test

import (
	"errors"
	"testing"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func TestSchemaMethodResultNestedAndInvalid(t *testing.T) {
	s := schema.Builtin()
	request := tl.Dynamic{Name: "users.getUsers"}
	for i := 0; i < 10; i++ {
		request = tl.Dynamic{Name: "invokeWithoutUpdates", Fields: map[string]any{"query": request}}
	}
	if result, err := s.MethodResult(request); err != nil || result != "Vector<User>" {
		t.Fatal(result, err)
	}
	cyclic := tl.Dynamic{Name: "invokeWithoutUpdates", Fields: map[string]any{}}
	cyclic.Fields["query"] = cyclic
	if _, err := s.MethodResult(cyclic); !errors.Is(err, tl.ErrLimit) {
		t.Fatal("cyclic request accepted", err)
	}
	for _, query := range []any{nil, tl.Dynamic{Name: "inputUserSelf"}, tl.Dynamic{Name: "missing"}} {
		if _, err := s.MethodResult(tl.Dynamic{Name: "invokeWithoutUpdates", Fields: map[string]any{"query": query}}); err == nil {
			t.Fatal("invalid query accepted")
		}
	}
	if got := tl.BindResult("Vector<Vector<X>>", "X", "long"); got != "Vector<Vector<long>>" {
		t.Fatal(got)
	}
	if got := tl.BindResult("SomeX", "X", "long"); got != "SomeX" {
		t.Fatal("partial token replaced", got)
	}
}

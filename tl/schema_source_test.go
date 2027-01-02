package tl_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func TestParseSchemaOwnsInputAndOrderedResultSets(t *testing.T) {
	a := []byte("last#a v:int = Group;\nsolo#b = Other;\nfirst#c = Group;\n")
	b := []byte("---functions---\nfetch#d = Group;\n")
	s, e := tl.ParseSchema(a, b)
	if e != nil {
		t.Fatal(e)
	}
	clear(a)
	clear(b)
	if s.Len() != 4 {
		t.Fatal(s.Len())
	}
	got := s.Result("Group")
	names := []string{got[0].Name, got[1].Name, got[2].Name}
	if !reflect.DeepEqual(names, []string{"fetch", "first", "last"}) {
		t.Fatal(names)
	}
	got[2].Fields[0].Name = "changed"
	original, _ := s.Declaration("last")
	if original.Fields[0].Name != "v" {
		t.Fatal("mutated live schema")
	}
	if _, e := tl.ParseSchema([]byte("invalid")); !errors.Is(e, tl.ErrParse) {
		t.Fatal(e)
	}
	if _, e := tl.ParseSchema(); !errors.Is(e, tl.ErrSchema) {
		t.Fatal(e)
	}
}

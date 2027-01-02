package tl

import (
	"fmt"
	"testing"
)

func TestFieldValidationScratchDoesNotCrossDeclarations(t *testing.T) {
	wide := func(name string, id uint32) Declaration {
		d := Declaration{Name: name, Constructor: id, Result: "Root"}
		d.Fields = append(d.Fields, Field{Name: "flags", Type: "#", Flag: -1})
		for i := 0; i < 20; i++ {
			d.Fields = append(d.Fields, Field{Name: fmt.Sprintf("f%d", i), Type: "flags.1?long", Flag: 1})
		}
		return d
	}
	a, b := wide("a", 1), wide("b", 2)
	if _, e := Build([]Declaration{a, b}); e != nil {
		t.Fatal(e)
	}
	b.Fields[0] = Field{Name: "other", Type: "#", Flag: -1}
	if _, e := Build([]Declaration{a, b}); e == nil {
		t.Fatal("borrowed a flag word from another declaration")
	}
	b = wide("b", 2)
	b.Fields[len(b.Fields)-1] = b.Fields[1]
	if _, e := Build([]Declaration{a, b}); e == nil {
		t.Fatal("duplicate field name accepted")
	}
}

package tl

import "testing"

func TestBuildRejectsMalformedConditionalFields(t *testing.T) {
	for _, fields := range [][]Field{
		{{Name: "future", Type: "flags.0?string", Flag: 0}},
		{{Name: "flags", Type: "#", Flag: -1}, {Name: "future", Type: "flags.1?string", Flag: 0}},
		{{Name: "flags", Type: "#", Flag: -1}, {Name: "future", Type: "flags.0?string", Flag: -1}},
		{{Name: "flags", Type: "#", Flag: -1}, {Name: "future", Type: "flags.0?", Flag: 0}},
		{{Name: "flags", Type: "#", Flag: -1}, {Name: "flags", Type: "int", Flag: -1}},
	} {
		if _, err := Build([]Declaration{{Name: "test", Constructor: 1, Result: "Bool", Fields: fields, Function: true}}); err == nil {
			t.Fatalf("malformed fields accepted: %+v", fields)
		}
	}
}

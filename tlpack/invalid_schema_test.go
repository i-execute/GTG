package tlpack

import (
	"testing"

	"github.com/i-execute/GTG/tl"
)

func TestCompileNeverDropsMethodsOrConditionalFields(t *testing.T) {
	good := tl.Declaration{Name: "good", Constructor: 1, Result: "Bool", Function: true}
	for _, bad := range []tl.Declaration{
		{Name: "bad", Constructor: 2, Result: "Bool", Function: true, Fields: []tl.Field{{Name: "future", Type: "flags.0?string", Flag: 0}}},
		{Name: "bad", Constructor: 2, Result: "Bool", Function: true, Fields: []tl.Field{{Name: "flags", Type: "#", Flag: -1}, {Name: "future", Type: "flags.1?string", Flag: 0}}},
		{Name: "bad", Constructor: 2, Result: "Bool", Function: true, Fields: []tl.Field{{Name: "missing", Type: "%MissingType", Flag: -1}}},
		{Name: "bad", Constructor: 2, Result: "%MissingResult", Function: true},
	} {
		if _, err := Compile([]tl.Declaration{good, bad}); err == nil {
			t.Fatal("invalid method silently accepted or discarded")
		}
	}
}

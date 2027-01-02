package main

import (
	"testing"

	"github.com/i-execute/GTG/internal/tlparse"
	"github.com/i-execute/GTG/tl"
)

func FuzzRenderTrimmedSchema(f *testing.F) {
	f.Add([]byte("vector#1cb5c415 {t:Type} # [ t ] = Vector t;\nnode#01020304 flags:# ready:flags.0?true data:bytes values:Vector<int> = Node;\n---functions---\ncall#05060708 id:long = Node;\n"))
	f.Fuzz(func(t *testing.T, source []byte) {
		if len(source) > 16<<10 {
			return
		}
		declarations, err := tlparse.Parse(source)
		if err != nil {
			return
		}
		if _, err := tl.Build(declarations); err != nil {
			return
		}
		for _, group := range typedGroups(declarations) {
			if _, err := renderTypedGroup(group); err != nil {
				t.Fatal(err)
			}
		}
	})
}

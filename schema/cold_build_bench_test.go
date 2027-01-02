package schema

import (
	"github.com/i-execute/GTG/tlpack"
	"os"
	"testing"
)

func BenchmarkCompileFromDesktopAPI(b *testing.B) {
	api, e := os.ReadFile("builtin_api.tl")
	if e != nil {
		b.Fatal(e)
	}
	b.ReportAllocs()
	for b.Loop() {
		s, e := BuildSchema(api)
		if e != nil {
			b.Fatal(e)
		}
		reg, e := tlpack.Compile(s.Declarations())
		if e != nil || reg.Len() < 1000 {
			b.Fatal(e)
		}
	}
}

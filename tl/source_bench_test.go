package tl

import (
	"os"
	"testing"
)

func BenchmarkSourceParseOfficialTL(b *testing.B) {
	data, e := os.ReadFile("../schema/builtin_api.tl")
	if e != nil {
		b.Fatal(e)
	}
	src := string(data)
	b.ReportAllocs()
	for b.Loop() {
		ds, e := ParseDeclarations(src)
		if e != nil || len(ds) < 2000 {
			b.Fatal(e)
		}
	}
}

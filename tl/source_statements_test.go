package tl

import (
	"errors"
	"testing"
)

func TestPhysicalLinesDoNotDefineTLStatementBoundaries(t *testing.T) {
	src := "old#a = Old; second#b = Other; // two declarations\nfuture#c flags:# // a split declaration\n   id:long\n label:flags.0?string = Future;\n---functions---\nget#d\n  request:Future\n = Future;"
	ds, e := ParseDeclarations(src)
	if e != nil || len(ds) != 4 || ds[2].Name != "future" || len(ds[2].Fields) != 3 || ds[2].Fields[2].Flag != 0 || !ds[3].Function {
		t.Fatalf("cannot load split/following declarations: %v %+v", e, ds)
	}
}
func TestMalformedTrailingExplicitDeclarationFailsClosed(t *testing.T) {
	for _, bad := range []string{"future#ff id:long", "future#ff id:long;", "future#ff id:long\n---functions---\nget#aa = Future;", "future#ff id:long\nnew#1d = Present;"} {
		if _, e := ParseDeclarations("good#aa = Valid;\n" + bad); !errors.Is(e, ErrParse) {
			t.Fatalf("incomplete or interrupted source accepted: %q, %v", bad, e)
		}
	}
}

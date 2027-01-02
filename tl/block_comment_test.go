package tl_test

import (
	"github.com/i-execute/GTG/tl"
	"testing"
)

func TestSourceBlockCommentsNeverPublishQuotedDeclarations(t *testing.T) {
	src := "old#abc = Old;\n/*\nwrong#bad = Wrong; // irrelevant here\n*/ other#def /* keep whitespace */ val:int = Other;"
	s, e := tl.ParseSchema([]byte(src))
	if e != nil {
		t.Fatal(e)
	}
	if _, ok := s.Declaration("wrong"); ok || s.Len() != 2 {
		t.Fatalf("comment became active: %v", s.Names())
	}
	if _, e = tl.ParseSchema([]byte("old#abc = Old; /* incomplete block")); e == nil {
		t.Fatal("unterminated block comment accepted")
	}
}

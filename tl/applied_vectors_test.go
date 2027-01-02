package tl_test

import (
	"bytes"
	"encoding/hex"
	"reflect"
	"testing"

	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

func TestAppliedVectorFormsAgainstTDLibCompiler(t *testing.T) {
	const src = "int ? = Int; vector#1cb5c415 {t:Type} # [ t ] = Vector t; shape data:(Vector int) values:(Vector (Vector int)) = Shape; ---functions--- demo.fetch = Vector (Vector int);"
	s, e := tl.ParseSchema([]byte(src))
	if e != nil {
		t.Fatal(e)
	}
	reg, e := tlpack.Compile(s.Declarations())
	if e != nil {
		t.Fatal(e)
	}
	d, ok := s.Constructor(0xb4bbe5a7)
	if !ok || d.Name != "demo.fetch" || d.Result != "Vector<Vector<int>>" {
		t.Fatalf("missing normalized official RPC: %+v", d)
	}
	reply, _ := hex.DecodeString("15c4b51c0100000015c4b51c01000000feffffff")
	expect, e := s.MethodResult(tl.Dynamic{Name: "demo.fetch"})
	if e != nil {
		t.Fatal(e)
	}
	v, unknown, e := s.DecodeExpect(reply, expect)
	if e != nil || unknown != nil || !reflect.DeepEqual(v, []any{[]any{int32(-2)}}) {
		t.Fatalf("typed reply: %v, %v, %v", v, unknown, e)
	}
	d, ok = s.Constructor(0xc7608c1e)
	if !ok || len(d.Fields) != 2 || d.Fields[0].Type != "Vector<int>" || d.Fields[1].Type != "Vector<Vector<int>>" {
		t.Fatalf("missing normalized official constructor: %+v", d)
	}
	got, _, e := reg.EncodeAnyTo(nil, "shape", map[string]any{"data": []any{int32(37)}, "values": []any{[]any{int32(-2)}}})
	if e != nil {
		t.Fatal(e)
	}
	want, _ := hex.DecodeString("1e8c60c715c4b51c010000002500000015c4b51c0100000015c4b51c01000000feffffff")
	if !bytes.Equal(got, want) {
		t.Fatalf("wire %x, expected %x", got, want)
	}
}

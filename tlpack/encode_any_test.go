package tlpack_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tlpack"
)

func TestEncodeAnyToOwnsWireAndResolvesGenericResults(t *testing.T) {
	r := schema.BuiltinRegistry()
	for _, n := range []int{0, 1, 253, 254, 4096, 524288} {
		payload := bytes.Repeat([]byte{0xa1}, n)
		fields := map[string]any{"type": "m", "w": 160, "h": 120, "bytes": payload}
		held, e := r.BuildAny("photoCachedSize", fields)
		if e != nil {
			t.Fatal(e)
		}
		other, e := tlpack.Encode(held)
		if e != nil {
			t.Fatal(e)
		}
		direct, typ, e := r.EncodeAnyTo(nil, "photoCachedSize", fields)
		if e != nil || typ != "PhotoSize" || !bytes.Equal(direct, other) {
			t.Fatalf("fresh %d type %s: %v", n, typ, e)
		}
		dst := make([]byte, 2, len(other)+2)
		dst[0] = 23
		appended, _, e := r.EncodeAnyTo(dst, "photoCachedSize", fields)
		if e != nil || appended[0] != 23 || !bytes.Equal(appended[2:], other) {
			t.Fatal(n, e)
		}
		clear(payload)
		if !bytes.Equal(other, direct) || !bytes.Equal(other, appended[2:]) {
			t.Fatal("wire aliases mutable source")
		}
		after, _ := tlpack.Encode(held)
		if !bytes.Equal(other, after) {
			t.Fatal("BuildAny no longer owns payload")
		}
		clear(direct)
		if len(payload) > 0 && payload[0] != 0 {
			t.Fatal("mutating wire touched input")
		}
	}
	fields := map[string]any{"query": map[string]any{"_": "help.getConfig"}}
	direct, typ, e := r.EncodeAnyTo(nil, "invokeWithoutUpdates", fields)
	if e != nil || typ != "Config" || len(direct) < 8 {
		t.Fatal(typ, e)
	}
	for _, bad := range []map[string]any{{"query": map[string]any{"_": "inputUserSelf"}}, {"bad": true}, {}} {
		dst := []byte{9, 8, 7}
		_, _, e = r.EncodeAnyTo(dst, "invokeWithoutUpdates", bad)
		if !errors.Is(e, tlpack.ErrCodec) || !bytes.Equal(dst, []byte{9, 8, 7}) {
			t.Fatal(bad, e)
		}
	}
}

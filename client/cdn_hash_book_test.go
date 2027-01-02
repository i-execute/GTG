package client

import (
	"testing"

	"github.com/i-execute/GTG/tlpack"
)

func TestCDNHashBookRetainsOnlyBoundedLookahead(t *testing.T) {
	reg := builtinSnapshot().Registry
	asValue := func(off int64) tlpack.Value {
		t.Helper()
		o, err := reg.BuildAny("fileHash", map[string]any{"offset": off, "limit": int32(4096), "hash": make([]byte, 32)})
		if err != nil {
			t.Fatal(err)
		}
		return tlpack.VObject(o)
	}
	list := make([]tlpack.Value, 2*cdnLookaheadHashes)
	for i := range list {
		list[i] = asValue(int64(i+1) * 4096)
	}
	list = append(list, asValue(0))
	book := newCDNHashBook(list)
	if len(book.byOff) != cdnLookaheadHashes {
		t.Fatalf("capacity=%d", len(book.byOff))
	}
	for i := range int64(4 * cdnLookaheadHashes) {
		off := i * 4096
		h, ok := book.take(off)
		if !ok {
			book.addList([]tlpack.Value{asValue(off)})
			h, ok = book.take(off)
		}
		if !ok || h.Offset != off || h.Limit != 4096 {
			t.Fatalf("missing required range at %d", off)
		}
		book.addList([]tlpack.Value{asValue(off)})
		if _, obsolete := book.byOff[off]; obsolete || len(book.byOff) > cdnLookaheadHashes {
			t.Fatalf("retained exhausted range %d", off)
		}
	}
	if len(book.byOff) != 0 {
		t.Fatal("did not release consumed metadata")
	}
}

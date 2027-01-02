package tlparse

import (
	"github.com/i-execute/GTG/tl"
	"testing"
)

func TestStrictWireOverlay(t *testing.T) {
	const service = "ping#7abe77ec ping_id:long = Pong;"
	const envelope = "gzip_packed#3072cfa1 packed_data:string = GzipPacked;"
	ds := func(text string) []tl.Declaration {
		v, e := ParseString(text)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	overlay := ds(envelope + "\n---functions---\n" + service)
	for _, tc := range []struct {
		name, mt string
		n        int
		bad      bool
	}{
		{"active envelope deduplicates", envelope, 1, false},
		{"commented service restored", envelope + "\n---functions---\n//" + service, 2, false},
		{"compact transition before service", envelope + " ---functions--- // methods\n//" + service, 2, false},
		{"spaced transition before service", envelope + " --- // delimiter\n functions ---\n//" + service, 2, false},
		{"service comment inside marker is not a declaration", envelope + "\n---\n//" + service + "\nfunctions ---", 1, false},
		{"block comment not a live service", envelope + "\n/*\n---functions---\n//" + service + "\n*/", 1, false},
		{"active service retained", envelope + "\n---functions---\n" + service, 2, false},
		{"unrelated or removed service not restored", envelope + "\n// removed ping", 1, false},
		{"renamed ID rejected", "some_other#3072cfa1 packed_data:string = GzipPacked;", 0, true},
		{"new ID rejected", "gzip_packed#3072cfa2 packed_data:string = GzipPacked;", 0, true},
		{"field mismatch rejected", "gzip_packed#3072cfa1 packed_data:long = GzipPacked;", 0, true},
		{"incompatible comment rejected", envelope + "\n---functions---\n//ping#7abe77ec ping_id:string = Pong;", 0, true},
		{"constructor vs function rejected", envelope + "\n//" + service, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ds, e := MergeWire(ds(tc.mt), overlay, tc.mt)
			if (e != nil) != tc.bad || len(ds) != tc.n {
				t.Fatalf("decls=%d err=%v", len(ds), e)
			}
		})
	}
}

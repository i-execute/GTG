package client

import (
	"bytes"
	"compress/gzip"
	"errors"
	"testing"
)

func packedResult(t *testing.T, data []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	if _, err := z.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return objectWire(t, "gzip_packed", map[string]any{"packed_data": string(b.Bytes())})
}

func TestNestedGzipResultsAndOwnership(t *testing.T) {
	x := &Client{}
	wire := objectWire(t, "userEmpty", map[string]any{"id": int64(42)})
	for i := 0; i < 3; i++ {
		wire = packedResult(t, wire)
	}
	object, matched, err := x.decodeObjectResult(wire, x.registryNow(), "User")
	if err != nil || !matched || object.Object().Plan().Name != "userEmpty" {
		t.Fatal("nested object result failed", err)
	}
	value, matched, err := x.decodeResult(wire, "User")
	if err != nil || !matched || value.Name != "userEmpty" {
		t.Fatal("nested map result failed", err)
	}
	clear(wire)
	id, _ := object.Object().Field("id")
	if actual, _ := id.Int64(); actual != 42 {
		t.Fatal("compressed object lost buffer ownership")
	}
}

func TestGzipResultDepthIsBounded(t *testing.T) {
	wire := objectWire(t, "boolTrue", nil)
	for i := 0; i <= maxGzipDepth; i++ {
		wire = packedResult(t, wire)
	}
	x := &Client{}
	if _, _, err := x.decodeResult(wire, "Bool"); !errors.Is(err, ErrReceiveLimit) {
		t.Fatal("unbounded map gzip recursion", err)
	}
	if _, _, err := x.decodeObjectResult(wire, x.registryNow(), "Bool"); !errors.Is(err, ErrReceiveLimit) {
		t.Fatal("unbounded object gzip recursion", err)
	}
}

func TestGzipOverflowIsRejectedInsteadOfTruncated(t *testing.T) {
	var compressed bytes.Buffer
	z := gzip.NewWriter(&compressed)
	if _, err := z.Write(make([]byte, maxGzipResult+4)); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if plain, err := unpackGzip(compressed.Bytes()); !errors.Is(err, ErrReceiveLimit) || len(plain) != 0 {
		t.Fatal("oversized result returned a truncated prefix", err)
	}
}

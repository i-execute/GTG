package client

import (
	"crypto/sha256"
	"testing"

	"github.com/i-execute/GTG/core"
)

type discardCDNWriter struct{}

func (discardCDNWriter) WriteAt(p []byte, _ int64) (int, error) { return len(p), nil }

func BenchmarkOrderedCDNRangeStaging(b *testing.B) {
	const chunk = 4096
	payload := make([]byte, chunk)
	digest := sha256.Sum256(payload)
	sink := cdnOrderedSink{step: chunk, limit: chunk, wake: make(chan struct{}), dst: discardCDNWriter{}, decrypt: func([]byte) error { return nil },
		lookup: func(off int64) (core.CDNFileHash, error) {
			return core.CDNFileHash{Offset: off, Limit: chunk, Hash: digest}, nil
		}}
	ctx := b.Context()
	b.ReportAllocs()
	b.SetBytes(chunk)
	var offset int64
	for b.Loop() {
		n, err := sink.accept(ctx, offset, payload)
		if err != nil || n != chunk {
			b.Fatal(n, err)
		}
		offset += chunk
	}
}

package core

import (
	"fmt"
	"testing"
)

func BenchmarkMTProtoBatchKernels(b *testing.B) {
	for _, size := range []int{4096, 65536} {
		for _, count := range []int{4, 8} {
			name := fmt.Sprintf("%dB/x%d", size, count)
			b.Run("Seal/sequential/"+name, func(b *testing.B) {
				streams := benchmarkSealStreams(b, count, size)
				b.SetBytes(int64(size * count))
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if err := sealBatchSequential(streams); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("Seal/batched/"+name, func(b *testing.B) {
				streams := benchmarkSealStreams(b, count, size)
				b.SetBytes(int64(size * count))
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if err := (&MTProto{}).SealBatch(streams); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("Open/sequential/"+name, func(b *testing.B) {
				streams := benchmarkOpenStreams(b, count, size)
				b.SetBytes(int64(size * count))
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if err := openBatchSequential(streams); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("Open/batched/"+name, func(b *testing.B) {
				streams := benchmarkOpenStreams(b, count, size)
				b.SetBytes(int64(size * count))
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if err := (&MTProto{}).OpenBatch(streams); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

func benchmarkSealStreams(b *testing.B, count, size int) []MTProtoSealStream {
	b.Helper()
	streams := make([]MTProtoSealStream, count)
	for i := range streams {
		box, err := NewMTProto(makePattern(256, byte(91+i)))
		if err != nil {
			b.Fatal(err)
		}
		streams[i] = MTProtoSealStream{Box: box, Dst: make([]byte, 0, size), Plaintext: makePattern(size, byte(111+i)), Direction: Direction(i & 1)}
	}
	return streams
}

func benchmarkOpenStreams(b *testing.B, count, size int) []MTProtoOpenStream {
	b.Helper()
	sealed := benchmarkSealStreams(b, count, size)
	if err := (&MTProto{}).SealBatch(sealed); err != nil {
		b.Fatal(err)
	}
	return makeOpenBatch(sealed)
}

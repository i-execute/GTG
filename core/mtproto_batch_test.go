package core

import (
	"bytes"
	"errors"
	"testing"
)

func TestMTProtoBatchMatchesSequential(t *testing.T) {
	for _, size := range []int{16, 4096} {
		for _, count := range []int{4, 6, 8} {
			batched := makeSealBatch(t, count, size, 19)
			sequential := makeSealBatch(t, count, size, 19)
			if err := (&MTProto{}).SealBatch(batched); err != nil {
				t.Fatal(err)
			}
			if err := sealBatchSequential(sequential); err != nil {
				t.Fatal(err)
			}
			for i := range batched {
				if batched[i].MessageKey != sequential[i].MessageKey || !bytes.Equal(batched[i].Ciphertext, sequential[i].Ciphertext) {
					t.Fatalf("seal size=%d count=%d stream=%d", size, count, i)
				}
			}
			batchedOpen := makeOpenBatch(batched)
			sequentialOpen := makeOpenBatch(sequential)
			if err := (&MTProto{}).OpenBatch(batchedOpen); err != nil {
				t.Fatal(err)
			}
			if err := openBatchSequential(sequentialOpen); err != nil {
				t.Fatal(err)
			}
			for i := range batchedOpen {
				if !bytes.Equal(batchedOpen[i].Plaintext, sequentialOpen[i].Plaintext) || !bytes.Equal(batchedOpen[i].Plaintext, batched[i].Plaintext) {
					t.Fatalf("open size=%d count=%d stream=%d", size, count, i)
				}
			}
		}
	}
}

func TestMTProtoOpenBatchRejectsAtomically(t *testing.T) {
	sealed := makeSealBatch(t, 8, 4096, 41)
	if err := (&MTProto{}).SealBatch(sealed); err != nil {
		t.Fatal(err)
	}
	opens := makeOpenBatch(sealed)
	badKey := append([]byte(nil), opens[5].MessageKey...)
	badKey[0] ^= 1
	opens[5].MessageKey = badKey
	if err := (&MTProto{}).OpenBatch(opens); !errors.Is(err, ErrMTProtoMessageKey) {
		t.Fatalf("error=%v", err)
	}
	for i := range opens {
		if opens[i].Plaintext != nil {
			t.Fatalf("stream=%d plaintext was retained", i)
		}
	}
}

func makeSealBatch(t *testing.T, count, size int, salt byte) []MTProtoSealStream {
	t.Helper()
	streams := make([]MTProtoSealStream, count)
	for i := range streams {
		box, err := NewMTProto(makePattern(256, salt+byte(i)))
		if err != nil {
			t.Fatal(err)
		}
		streams[i] = MTProtoSealStream{Box: box, Dst: make([]byte, 0, size), Plaintext: makePattern(size, salt+byte(count+i)), Direction: Direction(i & 1)}
	}
	return streams
}

func makeOpenBatch(sealed []MTProtoSealStream) []MTProtoOpenStream {
	streams := make([]MTProtoOpenStream, len(sealed))
	for i := range sealed {
		streams[i] = MTProtoOpenStream{Box: sealed[i].Box, Dst: make([]byte, 0, len(sealed[i].Plaintext)), Ciphertext: sealed[i].Ciphertext, MessageKey: sealed[i].MessageKey[:], Direction: sealed[i].Direction}
	}
	return streams
}

package core

import (
	"bytes"
	"testing"
)

func TestOpenNativeLargePacketAllocs(t *testing.T) {
	if nativeMTProtoOpenFused == nil || nativeIGEPrepare == nil || nativeSHA256Block == nil {
		t.Skip("requires fused AES/SHA kernel")
	}
	box, err := NewMTProto(makePattern(256, 25))
	if err != nil {
		t.Fatal(err)
	}
	defer box.Destroy()
	for _, size := range []int{4096, 8176, 8192, 8208, 524288} {
		plain := makePattern(size, 33)
		key, ct, err := box.Seal(make([]byte, 0, size), plain, ServerToClient)
		if err != nil {
			t.Fatal(err)
		}
		dst := make([]byte, 0, size)
		allocs := testing.AllocsPerRun(8, func() {
			got, err := box.Open(dst, key[:], ct, ServerToClient)
			if err != nil || !bytes.Equal(got, plain) {
				t.Fatalf("size=%d err=%v", size, err)
			}
		})
		if allocs != 0 {
			t.Errorf("%d-byte Open: %v allocs", size, allocs)
		}
	}
}

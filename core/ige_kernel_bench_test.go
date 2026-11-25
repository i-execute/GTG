package core

import "testing"

func BenchmarkIGEDecryptKernels(b *testing.B) {
	if nativeIGEPrepare == nil {
		b.Skip("AES-NI unavailable")
	}
	for _, size := range []int{4096, 65536, 1048576} {
		b.Run(sizeName(size), func(b *testing.B) {
			key := makePattern(32, byte(size))
			iv := makePattern(32, byte(size+1))
			plain := makePattern(size, byte(size+2))
			ige, err := NewIGE(key)
			if err != nil {
				b.Fatal(err)
			}
			ciphertext := make([]byte, size)
			if err := ige.Encrypt(ciphertext, plain, iv); err != nil {
				b.Fatal(err)
			}
			for _, kernel := range []struct {
				name string
				run  func([]byte)
			}{
				{name: "baseline", run: func(dst []byte) { decryptIGEAESNI(dst, ciphertext, &ige.dec, (*[32]byte)(iv)) }},
				{name: "folded", run: func(dst []byte) { decryptIGEFoldAESNI(dst, ciphertext, &ige.dec, (*[32]byte)(iv)) }},
			} {
				b.Run(kernel.name, func(b *testing.B) {
					dst := make([]byte, size)
					b.SetBytes(int64(size))
					b.ReportAllocs()
					b.ResetTimer()
					for b.Loop() {
						kernel.run(dst)
					}
				})
			}
		})
	}
}

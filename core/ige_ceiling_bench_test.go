package core

import "testing"

func BenchmarkIGEChainCeiling(b *testing.B) {
	if nativeIGEPrepare == nil || nativeIGEReferenceEncrypt == nil || nativeIGEReferenceDecrypt == nil {
		b.Skip("AES-NI unavailable")
	}
	const size = 4096 * 16
	key := makePattern(32, 91)
	iv := makePattern(32, 92)
	plain := makePattern(size, 93)
	ige, err := NewIGE(key)
	if err != nil {
		b.Fatal(err)
	}
	ciphertext := make([]byte, size)
	if err := ige.Encrypt(ciphertext, plain, iv); err != nil {
		b.Fatal(err)
	}
	for _, item := range []struct {
		name string
		run  func([]byte)
	}{
		{name: "encrypt_ceiling", run: func(dst []byte) { nativeIGEReferenceEncrypt(dst, plain, &ige.enc) }},
		{name: "decrypt_ceiling", run: func(dst []byte) { nativeIGEReferenceDecrypt(dst, ciphertext, &ige.dec) }},
		{name: "encrypt_ige", run: func(dst []byte) { _ = ige.Encrypt(dst, plain, iv) }},
		{name: "decrypt_ige", run: func(dst []byte) { _ = ige.Decrypt(dst, ciphertext, iv) }},
	} {
		b.Run(item.name, func(b *testing.B) {
			dst := make([]byte, size)
			b.SetBytes(size)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				item.run(dst)
			}
		})
	}
}

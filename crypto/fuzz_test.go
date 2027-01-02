package crypto

import "testing"

func FuzzParseHeader(f *testing.F) {
	f.Add([]byte(EnvelopeMagic + "\x03\x00"))
	f.Add([]byte("GTC1\x03\x0b\x00aes-256-gcm\x08\x00argon2id\x00\x00"))
	f.Add([]byte("GTC1\x03\x0b\x00aes-256-gcm\x08\x00argon2id\x04\x00nope"))
	f.Add([]byte("GTC1\xff"))
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		header, consumed, err := ParseHeader(data)
		if err == nil {
			if header.AEAD == "" || header.KDF == "" {
				t.Fatal("missing identifiers")
			}
			if consumed <= 0 || consumed > len(data) {
				t.Fatal("bad offset")
			}
			if _, _, err := ParseHeader(data[:consumed]); err != nil {
				t.Fatal("prefix does not reparse")
			}
		}
	})
}

package crypto

import (
	"bytes"
	"errors"
	"testing"
)

type swapAEAD struct {
	flip byte
}

func (s swapAEAD) ID() string     { return "swap-test" }
func (s swapAEAD) Version() int   { return 1 }
func (s swapAEAD) KeySize() int   { return 32 }
func (s swapAEAD) NonceSize() int { return 8 }

func (s swapAEAD) Seal(dst, nonce, key, plaintext, aad []byte) ([]byte, error) {
	out := append(dst[:len(dst):len(dst)], plaintext...)
	for index := range out {
		out[index] ^= s.flip ^ key[index%len(key)] ^ nonce[index%len(nonce)]
	}
	var mac byte
	for index, b := range aad {
		mac ^= b ^ key[index%len(key)]
	}
	out = append(out, mac)
	return out, nil
}

func (s swapAEAD) Open(dst, nonce, key, ciphertext, aad []byte) ([]byte, error) {
	if len(ciphertext) == 0 {
		return nil, ErrEnvelope
	}
	sealed := ciphertext[:len(ciphertext)-1]
	plain, err := s.Seal(dst, nonce, key, sealed, aad)
	if err != nil {
		return nil, err
	}
	mac := plain[len(plain)-1]
	out := plain[:len(plain)-1]
	if mac != ciphertext[len(ciphertext)-1] {
		clear(out)
		return nil, ErrEnvelope
	}
	return out, nil
}

type fixedKDF struct{}

func (fixedKDF) ID() string   { return "fixed-test" }
func (fixedKDF) Version() int { return 1 }

func (fixedKDF) Derive(password, salt, params []byte, length int) ([]byte, error) {
	out := make([]byte, length)
	for index := range out {
		out[index] = password[index%len(password)] ^ salt[index%len(salt)]
	}
	return out, nil
}

func TestRegistryRuntimeSwap(t *testing.T) {
	if err := RegisterAEAD("swap-test", 1, func() (AEAD, error) { return swapAEAD{flip: 0x5a}, nil }); err != nil {
		t.Fatal(err)
	}
	if err := RegisterKDF("fixed-test", 1, func() (KDF, error) { return fixedKDF{}, nil }); err != nil {
		t.Fatal(err)
	}
	salt := bytes.Repeat([]byte{7}, 16)
	header := Header{Version: FormatVersion, AEAD: "swap-test", KDF: "fixed-test"}
	envelope, err := Seal(header, []byte("pw"), salt, []byte("payload"), []byte("aad"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	plain, got, err := Open(envelope, []byte("pw"), []byte("aad"))
	if err != nil || !bytes.Equal(plain, []byte("payload")) || got != header {
		t.Fatalf("round trip %q %v %v", plain, got, err)
	}
	if _, _, err := Open(envelope, []byte("pw"), []byte("other")); err == nil {
		t.Fatal("aad mismatch accepted")
	}
}

func TestOldEnvelopeSurvivesDefaultSwap(t *testing.T) {
	salt := bytes.Repeat([]byte{3}, 16)
	header := Header{Version: FormatVersion, AEAD: "aes-256-gcm", KDF: "argon2id"}
	envelope, err := Seal(header, []byte("secret"), salt, []byte("legacy-data"), nil, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := RegisterAEAD("swap-test", 1, func() (AEAD, error) { return swapAEAD{flip: 1}, nil }); err != nil && !errors.Is(err, ErrRegister) {
		t.Fatal(err)
	}
	if err := SetDefaultAEAD("swap-test"); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = SetDefaultAEAD("aes-256-gcm") }()
	plain, got, err := Open(envelope, []byte("secret"), nil)
	if err != nil || !bytes.Equal(plain, []byte("legacy-data")) || got.AEAD != "aes-256-gcm" {
		t.Fatalf("legacy open %q %v %v", plain, got, err)
	}
	if _, _, err := Open(envelope, []byte("wrong"), nil); err == nil {
		t.Fatal("wrong password accepted")
	}
}

func TestDowngradeRefusedWithoutFlag(t *testing.T) {
	salt := bytes.Repeat([]byte{9}, 16)
	header := Header{Version: FormatVersion - 1, AEAD: "aes-256-gcm", KDF: "argon2id"}
	if _, err := Seal(header, []byte("pw"), salt, []byte("x"), nil, Options{}); !errors.Is(err, ErrDowngrade) {
		t.Fatalf("downgrade accepted: %v", err)
	}
	envelope, err := Seal(header, []byte("pw"), salt, []byte("x"), nil, Options{AllowDowngrade: true})
	if err != nil {
		t.Fatal(err)
	}
	plain, got, err := Open(envelope, []byte("pw"), nil)
	if err != nil || string(plain) != "x" || got.Version != FormatVersion-1 {
		t.Fatalf("old version open %q %v %v", plain, got, err)
	}
}

func TestUnknownAlgorithmCleanError(t *testing.T) {
	header := Header{Version: FormatVersion, AEAD: "aes-256-gcm", KDF: "argon2id"}
	head, err := EncodeHeader(header)
	if err != nil {
		t.Fatal(err)
	}
	tampered := append([]byte(nil), head...)
	tampered = append(tampered, bytes.Repeat([]byte{1}, 16+12+16)...)
	if _, _, err := ParseHeader(tampered); err != nil {
		t.Fatal(err)
	}
	bad := append([]byte(nil), head...)
	copy(bad[len(EnvelopeMagic)+1+2:], "nope")
	if _, _, err := ParseHeader(bad); !errors.Is(err, ErrUnknownAlgorithm) {
		t.Fatalf("unknown id accepted: %v", err)
	}
	if _, _, err := ParseHeader([]byte("junk")); !errors.Is(err, ErrHeader) {
		t.Fatalf("junk accepted: %v", err)
	}
}

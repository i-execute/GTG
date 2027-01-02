package crypto

import (
	"bytes"
	"testing"
)

func kemRoundTrip(t *testing.T, id string) {
	kem, err := ResolveKEM(id)
	if err != nil {
		t.Fatal(err)
	}
	generator, ok := kem.(KeyGenerator)
	if !ok {
		t.Fatal("no keygen")
	}
	public, private, err := generator.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	if len(public) != kem.PublicKeySize() || len(private) != kem.PrivateKeySize() {
		t.Fatalf("sizes pub %d priv %d", len(public), len(private))
	}
	ciphertext, shared, err := kem.Encapsulate(public)
	if err != nil {
		t.Fatal(err)
	}
	if len(ciphertext) != kem.CiphertextSize() || len(shared) != kem.SharedSecretSize() {
		t.Fatalf("sizes ct %d ss %d", len(ciphertext), len(shared))
	}
	recovered, err := kem.Decapsulate(private, ciphertext)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(recovered, shared) {
		t.Fatal("shared mismatch")
	}
	otherPublic, _, err := generator.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	_, foreign, err := kem.Encapsulate(otherPublic)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(foreign, shared) {
		t.Fatal("shared equals foreign")
	}
}

func TestKEMRoundTrips(t *testing.T) {
	kemRoundTrip(t, "ml-kem-768")
	kemRoundTrip(t, "x25519")
	kemRoundTrip(t, "hybrid-mlkem768-x25519")
}

func TestHybridNeedsBothHalves(t *testing.T) {
	head, _ := ResolveKEM("ml-kem-768")
	tail, _ := ResolveKEM("x25519")
	hybrid := NewHybridKEM("test-hybrid", head, tail)
	generator := hybrid.(KeyGenerator)
	public, private, err := generator.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, shared, err := hybrid.Encapsulate(public)
	if err != nil {
		t.Fatal(err)
	}
	mixed := append(append([]byte(nil), public[:len(public)-1]...), public[len(public)-1]^1)
	_, wrong, err := hybrid.Encapsulate(mixed)
	if err == nil && bytes.Equal(wrong, shared) {
		t.Fatal("tampered key accepted")
	}
	broken := append([]byte(nil), ciphertext...)
	broken[0] ^= 1
	recovered, err := hybrid.Decapsulate(private, broken)
	if err == nil && bytes.Equal(recovered, shared) {
		t.Fatal("tampered ciphertext accepted")
	}
}

func TestHybridEnvelopeRoundTrip(t *testing.T) {
	if err := RegisterKEM("hybrid-mlkem768-x25519", 1, func() (KEM, error) {
		head, err := ResolveKEM("ml-kem-768")
		if err != nil {
			return nil, err
		}
		tail, err := ResolveKEM("x25519")
		if err != nil {
			return nil, err
		}
		return NewHybridKEM("hybrid-mlkem768-x25519", head, tail), nil
	}); err == nil {
		t.Fatal("duplicate registration accepted")
	}
	kem, err := ResolveKEM("hybrid-mlkem768-x25519")
	if err != nil {
		t.Fatal(err)
	}
	if kem.ID() != "hybrid-mlkem768-x25519" || kem.Version() != 1 {
		t.Fatal("identity")
	}
	header := Header{Version: FormatVersion, AEAD: "aes-256-gcm", KDF: "argon2id", KEM: "hybrid-mlkem768-x25519"}
	encoded, err := EncodeHeader(header)
	if err != nil {
		t.Fatal(err)
	}
	parsed, consumed, err := ParseHeader(encoded)
	if err != nil || parsed.KEM != "hybrid-mlkem768-x25519" || consumed != len(encoded) {
		t.Fatalf("header %v %d %v", parsed, consumed, err)
	}
}

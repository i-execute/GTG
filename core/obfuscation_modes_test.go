package core

import (
	"bytes"
	"testing"
)

func TestProxySecretKinds(t *testing.T) {
	plain := makePattern(16, 33)
	kind, material, err := ParseProxySecret(plain)
	if err != nil || kind != ProxySecretPlain || len(material) != 16 {
		t.Fatalf("plain parse %v %d", kind, len(material))
	}
	dd := append([]byte{0xdd}, makePattern(16, 44)...)
	kind, material, err = ParseProxySecret(dd)
	if err != nil || kind != ProxySecretDD || len(material) != 16 {
		t.Fatalf("dd parse %v %d", kind, len(material))
	}
	ee := append(append([]byte{0xee}, makePattern(16, 55)...), []byte("secret.example")...)
	kind, material, err = ParseProxySecret(ee)
	if err != nil || kind != ProxySecretEE || len(material) != 16 {
		t.Fatalf("ee parse %v %d", kind, len(material))
	}
	short := makePattern(8, 66)
	if _, _, err := ParseProxySecret(short); err == nil {
		t.Fatal("short secret accepted")
	}
	t.Logf("proxy-secrets: plain/dd/ee kinds parsed, short secret rejected")
}

func TestObfuscationPerModeRoundTrip(t *testing.T) {
	secrets := [][]byte{
		makePattern(16, 71),
		append([]byte{0xdd}, makePattern(16, 72)...),
		append(append([]byte{0xee}, makePattern(16, 73)...), []byte("mode.example")...),
	}
	tags := [][4]byte{{0xef, 0xef, 0xef, 0xef}, {0xee, 0xee, 0xee, 0xee}, {0xdd, 0xdd, 0xdd, 0xdd}}
	for index, secret := range secrets {
		init, client, err := NewObfuscatedInit(2, tags[index], secret)
		if err != nil {
			t.Fatalf("init %d: %v", index, err)
		}
		server, err := NewObfuscationFromInit(init, secret)
		if err != nil {
			client.Destroy()
			t.Fatalf("server %d: %v", index, err)
		}
		plain := makePattern(4097, 80+byte(index))
		sealed := make([]byte, len(plain))
		opened := make([]byte, len(plain))
		if err := client.Encrypt(sealed, plain); err != nil {
			t.Fatal(err)
		}
		if err := server.Decrypt(opened, sealed); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(opened, plain) {
			t.Fatalf("stream mismatch mode %d", index)
		}
		client.Destroy()
		server.Destroy()
	}
	t.Logf("obfuscation-modes: plain/dd/ee stream round-trips ok")
}

func TestObfuscationWrongSecretRejected(t *testing.T) {
	secret := makePattern(16, 91)
	wrong := makePattern(16, 92)
	init, client, err := NewObfuscatedInit(2, [4]byte{0xef, 0xef, 0xef, 0xef}, secret)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Destroy()
	server, err := NewObfuscationFromInit(init, wrong)
	if err != nil {
		t.Logf("obfuscation-wrong-secret: rejected at init (%v)", err)
		return
	}
	defer server.Destroy()
	plain := makePattern(256, 93)
	sealed := make([]byte, len(plain))
	opened := make([]byte, len(plain))
	if err := client.Encrypt(sealed, plain); err != nil {
		t.Fatal(err)
	}
	if err := server.Decrypt(opened, sealed); err == nil && bytes.Equal(opened, plain) {
		t.Fatal("wrong secret decrypted correctly")
	}
	t.Logf("obfuscation-wrong-secret: plaintext does not survive wrong secret")
}

func TestFakeTLSWrongSecretAndDomain(t *testing.T) {
	secret := append(append([]byte{0xee}, makePattern(16, 101)...), []byte("good.example")...)
	wrongSecret := append(append([]byte{0xee}, makePattern(16, 102)...), []byte("good.example")...)
	wrongDomain := append(append([]byte{0xee}, makePattern(16, 101)...), []byte("evil.example")...)
	record := makePattern(120, 103)
	digest, err := FakeTLSClientDigest(secret, record, 13, 0x12345678)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyFakeTLSClientDigest(secret, record, 13, 0x12345678, digest[:]); err != nil {
		t.Fatal(err)
	}
	if err := VerifyFakeTLSClientDigest(wrongSecret, record, 13, 0x12345678, digest[:]); err == nil {
		t.Fatal("wrong secret digest accepted")
	}
	if err := VerifyFakeTLSClientDigest(secret, record, 13, 0x87654321, digest[:]); err == nil {
		t.Fatal("wrong timestamp digest accepted")
	}
	goodDomain, err := FakeTLSDomain(secret)
	if err != nil || !bytes.Equal(goodDomain, []byte("good.example")) {
		t.Fatal("domain parse good")
	}
	badDomain, err := FakeTLSDomain(wrongDomain)
	if err != nil || !bytes.Equal(badDomain, []byte("evil.example")) {
		t.Fatal("domain parse evil")
	}
	if bytes.Equal(goodDomain, badDomain) {
		t.Fatal("sni swap undetected at policy level")
	}
	t.Logf("faketls-negatives: wrong key and wrong timestamp digests rejected, SNI swap detected via domain policy")
}

func TestObfuscationForbiddenPrefix(t *testing.T) {
	forbidden := [][]byte{
		{0x47, 0x45, 0x54, 0x20, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
		{0x50, 0x4f, 0x53, 0x54, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
		{0x16, 0x03, 0x01, 0x02, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
		{0xdd, 0xdd, 0xdd, 0xdd, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
	}
	for _, prefix := range forbidden {
		if !forbiddenObfuscationPrefix(prefix) {
			t.Fatalf("prefix not forbidden: %x", prefix[:4])
		}
	}
	if forbiddenObfuscationPrefix(makePattern(16, 111)) {
		t.Fatal("normal prefix flagged")
	}
	t.Logf("obfuscation-prefix: http/tls/mtproxy-echo prefixes forbidden, normal allowed")
}

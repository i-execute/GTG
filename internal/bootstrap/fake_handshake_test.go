package bootstrap

import (
	"context"
	"crypto/rand"
	"errors"
	"testing"

	"github.com/i-execute/GTG/core"
)

func TestFakeHandshakeEncryptedRoundTrip(t *testing.T) {
	server, err := StartFake(FakeConfig{Handshake: true})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	public, fingerprint := server.PublicKey()
	if fingerprint == 0 || len(public.Modulus) == 0 {
		t.Fatal("public key rejected")
	}
	before := HandshakeCount()
	result, err := CreateAuthKeyWithKeys(context.Background(), server.Addr(), Intermediate, false, 1, []core.RSAPublicKey{public}, rand.Reader)
	if err != nil {
		var failure authFailureError
		if errors.As(err, &failure) {
			t.Fatalf("auth key: stage=%s", failure.stage)
		}
		t.Fatalf("auth key: %v", err)
	}
	if len(result.AuthKey) != 256 {
		t.Fatalf("auth key length = %d", len(result.AuthKey))
	}
	if count := HandshakeCount(); count != before+1 {
		t.Fatalf("handshake count = %d", count)
	}
	session, err := DialEncrypted(context.Background(), result)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer session.Close()
	if err := session.Ping(42); err != nil {
		t.Fatalf("ping: %v", err)
	}
	if session.Salt() != result.ServerSalt {
		t.Fatalf("salt rejected")
	}
}

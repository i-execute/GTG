package client

import (
	"context"
	"testing"

	"github.com/i-execute/GTG/session"
)

func TestCreateAuthKeyValidationAndDCMapResolver(t *testing.T) {
	if _, err := CreateAuthKey(context.Background(), "", Intermediate, false, 2); err == nil {
		t.Fatal("expected error for empty endpoint")
	}
	if _, err := CreateAuthKey(context.Background(), "127.0.0.1:443", Intermediate, false, 0); err == nil {
		t.Fatal("expected error for zero dc")
	}
	resolver := DCMapResolver([]session.DC{{ID: 2, Address: "127.0.0.1", Port: 443}}, Intermediate, false)
	if _, err := resolver(context.Background(), Config{}, 99); err == nil {
		t.Fatal("expected error for unknown DC 99")
	}
	var res AuthKeyResult
	res.AuthKey = []byte{1, 2, 3, 4}
	res.ServerSalt = [8]byte{9, 8, 7, 6, 5, 4, 3, 2}
	res.Clear()
	if res.AuthKey != nil || res.ServerSalt != [8]byte{} {
		t.Fatal("Clear did not wipe key material")
	}
}

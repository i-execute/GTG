package client

import "testing"

func TestUnregisteredKeyNeedsAuthorization(t *testing.T) {
	if !IsSessionInvalid(&RPCError{Code: 401, Message: "AUTH_KEY_UNREGISTERED"}) {
		t.Fatal("fresh/revoked key not recognized")
	}
	if IsSessionInvalid(&RPCError{Code: 420, Message: "FLOOD_WAIT_3"}) {
		t.Fatal("flood wait must not discard authorization")
	}
}

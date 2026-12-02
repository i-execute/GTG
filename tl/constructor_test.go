package tl

import "testing"

func TestConstructorIDReferenceVectors(t *testing.T) {
	vectors := []struct {
		declaration string
		constructor uint32
	}{
		{"boolTrue = Bool", 0x997275b5},
		{"boolFalse = Bool;", 0xbc799737},
		{"error code:int text:string = Error", 0xc4b9f9bb},
		{"rpc_error error_code:int error_message:string = RpcError", 0x2144ca19},
	}
	for _, vector := range vectors {
		if !VerifyConstructorID(vector.constructor, vector.declaration) {
			t.Fatalf("%q = %08x", vector.declaration, ConstructorID(vector.declaration))
		}
		if VerifyConstructorID(vector.constructor^1, vector.declaration) {
			t.Fatalf("accepted %q", vector.declaration)
		}
	}
}

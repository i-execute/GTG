package client

import (
	"encoding/binary"
	"testing"
)

func TestDecodeRPCResultRootVector(t *testing.T) {
	payload := make([]byte, 12)
	binary.LittleEndian.PutUint32(payload[0:], 0x1cb5c415)
	binary.LittleEndian.PutUint32(payload[4:], 1)
	binary.LittleEndian.PutUint32(payload[8:], 0x997275b5)
	message := make([]byte, 12+len(payload))
	binary.LittleEndian.PutUint32(message[0:], 0xf35c6d01)
	binary.LittleEndian.PutUint64(message[4:], 7)
	copy(message[12:], payload)
	instance := &Client{}
	instance.snapshot.Store(builtinSnapshot())
	value, matched, err := instance.decodeRPCResult(message, 7, "Vector<Bool>")
	if err != nil || !matched {
		t.Fatalf("decode failed: %v matched=%v", err, matched)
	}
	if value.Name != "Vector<Bool>" {
		t.Fatalf("name rejected: %q", value.Name)
	}
	items, ok := value.Fields["items"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("items rejected: %#v", value.Fields)
	}
}

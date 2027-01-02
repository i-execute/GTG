package calls

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"testing"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func TestCallCommitmentWireLengthAndValue(t *testing.T) {
	relay, _, _ := callPair(t)
	want := sha256.Sum256(relay.gA)
	if !bytes.Equal(relay.gAHash, want[:]) {
		t.Fatalf("phone.requestCall used a %d-byte commitment, want full SHA-256", len(relay.gAHash))
	}
}

func TestProtocolWireTransportPreferences(t *testing.T) {
	types := schema.Builtin()
	for flag := range uint32(4) {
		p := DefaultProtocol()
		p.UDPP2P = flag&1 != 0
		p.UDPReflector = flag&2 != 0
		raw, err := types.Encode(p.dynamic())
		if err != nil {
			t.Fatal(err)
		}
		if len(raw) < 8 || binary.LittleEndian.Uint32(raw[4:8]) != flag {
			t.Errorf("preferences %02b: wire flags %x", flag, raw)
		}
	}
}

func TestWireCallReplySequence(t *testing.T) {
	relay, a, b := callPair(t)
	if a.CallID() != 77 || b.CallID() != 77 || a.State() != StateActive || b.State() != StateActive || len(relay.gAHash) != sha256.Size {
		t.Fatal("official waiting/accepted/final sequence did not complete")
	}
	if err := a.absorb(tl.Dynamic{Name: "phoneCallWaiting", Fields: map[string]any{"id": int64(10000)}}, "phoneCallWaiting"); err == nil || a.CallID() != 77 {
		t.Fatal("call ID changed")
	}
}

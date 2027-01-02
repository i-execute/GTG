package calls

import (
	"context"
	"errors"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func TestDiscardIsBoundToActiveCall(t *testing.T) {
	relay, a, _ := callPair(t)
	ctx := context.Background()
	if err := a.OnDiscarded(tl.Dynamic{Name: "phoneCallDiscarded", Fields: map[string]any{"id": a.CallID() + 1}}); !errors.Is(err, ErrCall) || a.State() != StateActive {
		t.Fatal("unrelated update changed this call")
	}
	if err := a.Discard(ctx, 0, tl.Dynamic{Name: "phoneCallDiscardReasonHangup"}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := a.AuthKey(); !errors.Is(err, ErrCall) {
		t.Fatal("ended call returned a key")
	}
	if _, err := a.Fingerprint(); !errors.Is(err, ErrCall) {
		t.Fatal("ended call returned a fingerprint")
	}
	n := len(relay.requests)
	if err := a.SendSignalingData(ctx, []byte("synthetic")); !errors.Is(err, ErrCall) || len(relay.requests) != n {
		t.Fatal("ended call emitted signaling")
	}
	if got := a.OnSignalingData([]byte("synthetic")); len(got) != 0 {
		t.Fatal("ended call accepted signaling")
	}
	if err := a.OnDiscarded(tl.Dynamic{Name: "phoneCallDiscarded", Fields: map[string]any{"id": a.CallID()}}); err != nil {
		t.Fatal("duplicate end should be harmless", err)
	}
}

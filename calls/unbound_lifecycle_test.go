package calls

import (
	"context"
	"errors"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func TestUnboundCallOperationsReturnErrors(t *testing.T) {
	for label, h := range map[string]*Call{"nil": nil, "new": {}} {
		for opname, op := range map[string]func() error{
			"accepted":    func() error { return h.OnAccepted(nil) },
			"confirmed":   func() error { return h.OnConfirmed(nil, 0) },
			"confirm":     func() error { return h.Confirm(context.Background()) },
			"received":    func() error { return h.Received(context.Background()) },
			"fingerprint": func() error { _, e := h.Fingerprint(); return e },
			"key":         func() error { _, e := h.AuthKey(); return e },
		} {
			t.Run(label+"/"+opname, func(t *testing.T) {
				defer func() {
					if recover() != nil {
						t.Error("panicked instead of returning ErrCall")
					}
				}()
				if !errors.Is(op(), ErrCall) {
					t.Error("unbound handle did not return ErrCall")
				}
			})
		}
	}
}
func TestDiscardedCallDoesNotSendReceivedNotification(t *testing.T) {
	count := 0
	h := &Call{invoker: groupResult(func(tl.Dynamic) tl.Dynamic { count++; return tl.Dynamic{Name: "boolTrue"} }), callID: 42, state: StateDiscarded}
	if e := h.Received(context.Background()); !errors.Is(e, ErrCall) || count != 0 {
		t.Errorf("finalized handle issued %d RPCs; err=%v", count, e)
	}
}

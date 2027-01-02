package secret

import (
	"context"
	"errors"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func TestUnboundChatOperationsReturnErrors(t *testing.T) {
	for label, h := range map[string]*Chat{"nil": nil, "new": {}} {
		for opname, op := range map[string]func() error{
			"exchange":         func() error { return h.CompleteExchange(nil) },
			"verify":           func() error { return h.VerifyFingerprint([8]byte{}) },
			"fingerprint":      func() error { _, e := h.Fingerprint(); return e },
			"visualization":    func() error { _, e := h.Visualization(); return e },
			"handle":           func() error { _, e := h.HandleMessage(nil); return e },
			"message-with-ttl": func() error { _, e := h.SendMessage(context.Background(), "fixture", 1); return e },
			"media-with-ttl": func() error {
				_, e := h.SendMedia(context.Background(), "fixture", tl.Dynamic{Name: "decryptedMessageMediaEmpty"}, 1)
				return e
			},
		} {
			t.Run(label+"/"+opname, func(t *testing.T) {
				defer func() {
					if recover() != nil {
						t.Error("panicked instead of returning ErrSecret")
					}
				}()
				if !errors.Is(op(), ErrSecret) {
					t.Error("unbound handle did not return ErrSecret")
				}
			})
		}
	}
}

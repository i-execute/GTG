package secret

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func TestTelegramServiceActionLayout(t *testing.T) {
	for _, tc := range []struct {
		id     string
		wire   string
		action tl.Dynamic
	}{
		{"notify-layer", "604116730807060504030201838804f38f000000", tl.Dynamic{Name: "decryptedMessageActionNotifyLayer", Fields: map[string]any{"layer": int32(143)}}},
		{"set-message-ttl", "604116730807060504030201ec3a73a13c000000", tl.Dynamic{Name: "decryptedMessageActionSetMessageTTL", Fields: map[string]any{"ttl_seconds": int32(60)}}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			reference, err := hex.DecodeString(tc.wire)
			if err != nil {
				t.Fatal(err)
			}
			msg := tl.Dynamic{Name: "decryptedMessageService", Fields: map[string]any{"random_id": int64(0x0102030405060708), "action": tc.action}}
			got, err := Schema().Encode(msg)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, reference) {
				t.Fatalf("encoded %x; want %x", got, reference)
			}
			decoded, unrecognized, err := Schema().Decode(reference)
			if err != nil || unrecognized != nil {
				t.Fatalf("decode: unknown=%v err=%v", unrecognized, err)
			}
			action, ok := decoded.Fields["action"].(tl.Dynamic)
			if !ok || action.Name != tc.action.Name {
				t.Fatalf("decoded action %v", action.Name)
			}
			if _, ok := decoded.Fields["ttl"]; ok {
				t.Fatal("service message has no TTL field")
			}
		})
	}
}

func TestSendServiceCannotCarryMessageTTL(t *testing.T) {
	for _, ttl := range []int32{-1, 1} {
		var chat *Chat
		if _, err := chat.SendService(context.Background(), tl.Dynamic{Name: "decryptedMessageActionNoop"}, ttl); !errors.Is(err, ErrSecret) {
			t.Fatal(err)
		}
	}
}

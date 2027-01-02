package secret

import (
	"context"
	"encoding/hex"
	"reflect"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func TestWebPageAndVenueMediaDelivery(t *testing.T) {
	ctx := context.Background()
	relay, sideA, sideB := newRelay(t)
	sender, receiver := handshakePair(t, ctx, relay, sideA, sideB)
	for _, tc := range []struct {
		id, wire string
		value    tl.Dynamic
	}{
		{"web", "d81105e51968747470733a2f2f6578616d706c652e696e76616c69642f610000", tl.Dynamic{Name: "decryptedMessageMediaWebPage", Fields: map[string]any{"url": "https://example.invalid/a"}}},
		{"venue", "6ff50d8a000000000000e03f000000000000f4bf07466978747572650454657374000000056c6f63616c000002343200", tl.Dynamic{Name: "decryptedMessageMediaVenue", Fields: map[string]any{"lat": 0.5, "long": -1.25, "title": "Fixture", "address": "Test", "provider": "local", "venue_id": "42"}}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			b, err := Schema().Encode(tc.value)
			if err != nil || hex.EncodeToString(b) != tc.wire {
				t.Fatalf("metadata wire %x, err %v", b, err)
			}
			id, err := sender.SendMedia(ctx, "fixture", tc.value, 0)
			if err != nil {
				t.Fatal(err)
			}
			got, err := receiver.HandleMessage(relay.inboxB[len(relay.inboxB)-1])
			if err != nil {
				t.Fatal(err)
			}
			if got.RandomID != id || got.Media.Name != tc.value.Name || !reflect.DeepEqual(got.Media.Fields, tc.value.Fields) {
				t.Fatalf("media mismatch: %+v", got.Media)
			}
		})
	}
}

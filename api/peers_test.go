package api

import (
	"context"
	"errors"
	"testing"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/tl"
)

type sequenceCapture struct {
	requests []tl.Dynamic
	results  []tl.Dynamic
}

func (x *sequenceCapture) Call(ctx context.Context, value tl.Dynamic) (tl.Dynamic, error) {
	x.requests = append(x.requests, value)
	result := x.results[0]
	x.results = x.results[1:]
	return result, nil
}

func TestSendToCachedPeer(t *testing.T) {
	cache := entities.New()
	if err := cache.Put(entities.Entity{ID: 7, AccessHash: 8, Kind: entities.User}); err != nil {
		t.Fatal(err)
	}
	capture := &sequenceCapture{results: []tl.Dynamic{{Name: "updates", Fields: map[string]any{}}}}
	client, err := NewWithEntities(capture, cache)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.SendTo(context.Background(), 7, "hello"); err != nil {
		t.Fatal(err)
	}
	request := capture.requests[0]
	peer := request.Fields["peer"].(tl.Dynamic)
	if request.Name != "messages.sendMessage" || peer.Name != "inputPeerUser" || peer.Fields["access_hash"] != int64(8) {
		t.Fatal("cached peer send mismatch")
	}
}

func TestResolveUsernameIngestsAndSends(t *testing.T) {
	capture := &sequenceCapture{results: []tl.Dynamic{
		{Name: "contacts.resolvedPeer", Fields: map[string]any{"peer": tl.Dynamic{Name: "peerUser", Fields: map[string]any{"user_id": int64(7)}}, "users": []any{tl.Dynamic{Name: "user", Fields: map[string]any{"id": int64(7), "access_hash": int64(8), "username": "name"}}}}},
		{Name: "updates", Fields: map[string]any{}},
	}}
	client, err := NewWithEntities(capture, entities.New())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.SendToUsername(context.Background(), "@name", "hello"); err != nil {
		t.Fatal(err)
	}
	if len(capture.requests) != 2 || capture.requests[0].Name != "contacts.resolveUsername" || capture.requests[1].Name != "messages.sendMessage" {
		t.Fatal("username resolution call sequence mismatch")
	}
}

func TestAmbiguousPeersDoNotSendOrEdit(t *testing.T) {
	cache := entities.New()
	for _, value := range []entities.Entity{{Kind: entities.User, ID: 77, AccessHash: 51, Username: "person"}, {Kind: entities.Channel, ID: 77, AccessHash: 25, Username: "person"}} {
		if err := cache.Put(value); err != nil {
			t.Fatal(err)
		}
	}
	capture := &sequenceCapture{}
	c, err := NewWithEntities(capture, cache)
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range []func() (tl.Dynamic, error){func() (tl.Dynamic, error) { return c.SendTo(t.Context(), 77, "hello") }, func() (tl.Dynamic, error) { return c.EditMessage(t.Context(), 77, 12, "changed") }, func() (tl.Dynamic, error) { return c.SendToUsername(t.Context(), "person", "hello") }} {
		_, err := call()
		if !errors.Is(err, entities.ErrAmbiguousPeer) || !errors.Is(err, ErrAPI) {
			t.Fatalf("expected ambiguity: %v", err)
		}
	}
	if len(capture.requests) != 0 {
		t.Fatal("transport was invoked for an ambiguous recipient")
	}
	capture.results = []tl.Dynamic{{Name: "updates"}}
	if _, err := c.SendTo(t.Context(), -1000000000077, "hello"); err != nil {
		t.Fatal(err)
	}
	peer := capture.requests[0].Fields["peer"].(tl.Dynamic)
	if peer.Name != "inputPeerChannel" || peer.Fields["access_hash"] != int64(25) {
		t.Fatalf("wrong destination: %+v", peer)
	}
}

func TestExplicitResolveUsesAuthoritativePeerNotStaleAlias(t *testing.T) {
	cache := entities.New()
	if err := cache.Put(entities.Entity{Kind: entities.User, ID: 77, AccessHash: 51, Username: "person"}); err != nil {
		t.Fatal(err)
	}
	capture := &sequenceCapture{results: []tl.Dynamic{
		{Name: "contacts.resolvedPeer", Fields: map[string]any{"peer": tl.Dynamic{Name: "peerChannel", Fields: map[string]any{"channel_id": int64(77)}}, "chats": []any{tl.Dynamic{Name: "channel", Fields: map[string]any{"id": int64(77), "access_hash": int64(25), "username": "person"}}}}},
		{Name: "contacts.resolvedPeer", Fields: map[string]any{"users": []any{}}},
		{Name: "contacts.resolvedPeer", Fields: map[string]any{"peer": tl.Dynamic{Name: "peerChat", Fields: map[string]any{"chat_id": int64(88)}}}},
	}}
	c, err := NewWithEntities(capture, cache)
	if err != nil {
		t.Fatal(err)
	}
	peer, err := c.ResolveUsername(t.Context(), "person")
	if err != nil || peer.Name != "inputPeerChannel" || peer.Fields["access_hash"] != int64(25) {
		t.Fatalf("got %+v, %v", peer, err)
	}
	for range 2 {
		if _, err := c.ResolveUsername(t.Context(), "person"); !errors.Is(err, ErrAPI) {
			t.Fatalf("used stale alias for invalid response: %v", err)
		}
	}
	if len(capture.requests) != 3 {
		t.Fatalf("unexpected requests: %+v", capture.requests)
	}
}

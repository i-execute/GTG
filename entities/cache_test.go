package entities

import (
	"testing"

	"github.com/i-execute/GTG/tl"
)

func TestMinEntityDoesNotOverwriteNonMinAccessHash(t *testing.T) {
	c := New()
	if err := c.Ingest(tl.Dynamic{
		Name: "channel",
		Fields: map[string]any{
			"id":          int64(2000001234),
			"access_hash": int64(9876543210123),
			"username":    "admin_group",
			"min":         false,
		},
	}); err != nil {
		t.Fatalf("ingest full channel: %v", err)
	}

	// Incoming min channel carrying a different non-zero min access_hash must NOT overwrite the full hash.
	if err := c.Ingest(tl.Dynamic{
		Name: "channel",
		Fields: map[string]any{
			"id":          int64(2000001234),
			"access_hash": int64(1111111111111),
			"min":         true,
		},
	}); err != nil {
		t.Fatalf("ingest min channel: %v", err)
	}

	got, ok := c.GetID(2000001234)
	if !ok {
		t.Fatalf("expected cached channel")
	}
	if got.AccessHash != 9876543210123 || got.Min {
		t.Fatalf("min entity corrupted full access_hash: %+v", got)
	}
	if got.Username != "admin_group" {
		t.Fatalf("min entity erased username: %+v", got)
	}
}

func TestBotAPINegativeChatIDNormalization(t *testing.T) {
	c := New()
	if err := c.Put(Entity{
		ID:         2000001234,
		AccessHash: 555666777888,
		Kind:       Channel,
	}); err != nil {
		t.Fatalf("put channel: %v", err)
	}
	if err := c.Put(Entity{
		ID:   445566,
		Kind: Chat,
	}); err != nil {
		t.Fatalf("put chat: %v", err)
	}

	// Supergroup/channel Bot API ID: -1002000001234
	ent, ok := c.GetID(-1002000001234)
	if !ok || ent.ID != 2000001234 || ent.Kind != Channel {
		t.Fatalf("GetID(-100...) = (%+v, %v)", ent, ok)
	}
	peer, ok := c.PeerByID(-1002000001234)
	if !ok || peer.Name != "inputPeerChannel" || peer.Fields["channel_id"] != int64(2000001234) {
		t.Fatalf("PeerByID(-100...) = (%+v, %v)", peer, ok)
	}
	ch, ok := c.ChannelByID(-1002000001234)
	if !ok || ch.Name != "inputChannel" || ch.Fields["channel_id"] != int64(2000001234) || ch.Fields["access_hash"] != int64(555666777888) {
		t.Fatalf("ChannelByID(-100...) = (%+v, %v)", ch, ok)
	}

	// Basic group Bot API ID: -445566
	chatPeer, ok := c.PeerByID(-445566)
	if !ok || chatPeer.Name != "inputPeerChat" || chatPeer.Fields["chat_id"] != int64(445566) {
		t.Fatalf("PeerByID(-chat) = (%+v, %v)", chatPeer, ok)
	}
}

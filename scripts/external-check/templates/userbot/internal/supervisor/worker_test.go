package supervisor

import (
	"io"
	"log/slog"
	"testing"

	"github.com/i-execute/GTG-MTProto-template/internal/config"
	"github.com/i-execute/GTG/tl"
)

func TestExtractEnvelopesShortMessagesAndSelfPeer(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	w := NewAccountWorker(config.AccountConfig{ID: "primary", CommandPrefix: "."}, log, nil, make(chan *Envelope, 4))
	w.mu.Lock()
	w.selfID = 100001
	w.mu.Unlock()

	peer, ok := w.resolvePeer(100001)
	if !ok || peer.Name != "inputPeerSelf" {
		t.Fatalf("expected inputPeerSelf, got ok=%v peer=%+v", ok, peer)
	}

	env := w.extractEnvelope(testObject(t, tl.Dynamic{
		Name: "updateShortMessage",
		Fields: map[string]any{
			"date": int32(1), "pts": int32(1), "pts_count": int32(1),
			"out":     true,
			"id":      int32(42),
			"user_id": int64(100001),
			"message": ".status",
		},
	}))
	if env == nil {
		t.Fatal("missing short message envelope")
	}
	if !env.Outgoing || env.ChatID != 100001 || env.UserID != 100001 || env.MessageID != 42 || env.Text != ".status" {
		t.Fatalf("unexpected short message envelope: %+v", env)
	}

	chatEnv := w.extractEnvelope(testObject(t, tl.Dynamic{
		Name: "updateShortChatMessage",
		Fields: map[string]any{
			"date": int32(1), "pts": int32(1), "pts_count": int32(1),
			"out":     true,
			"id":      int32(99),
			"chat_id": int64(555001),
			"from_id": int64(100001),
			"message": ".help",
		},
	}))
	if chatEnv == nil || chatEnv.ChatID != 555001 || chatEnv.UserID != 100001 || chatEnv.Text != ".help" {
		t.Fatalf("unexpected short chat envelope: %+v", chatEnv)
	}

	upgraded := w.upgradeMentionEntities([]any{
		tl.Dynamic{
			Name:   "messageEntityMentionName",
			Fields: map[string]any{"offset": int32(0), "length": int32(5), "user_id": int64(100001)},
		},
	})
	ent := upgraded[0].(tl.Dynamic)
	if ent.Name != "inputMessageEntityMentionName" {
		t.Fatalf("expected inputMessageEntityMentionName, got %+v", ent)
	}
	iu := ent.Fields["user_id"].(tl.Dynamic)
	if iu.Name != "inputUserSelf" {
		t.Fatalf("expected inputUserSelf, got %+v", iu)
	}
}

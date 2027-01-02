package runtime

import (
	"errors"
	"testing"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/tl"
)

func TestRepliesToStoryNeverBecomeStandaloneMessages(t *testing.T) {
	n := DecodeMTProtoMessageValue(retainedWire(t, retainedValue(t, "message", map[string]any{"id": int32(90), "peer_id": retainedValue(t, "peerUser", map[string]any{"user_id": int64(45)}), "message": "agree", "reply_to": retainedValue(t, "messageReplyStoryHeader", map[string]any{"peer": retainedValue(t, "peerChannel", map[string]any{"channel_id": int64(44)}), "story_id": int32(27)})})))
	b := decodeBot(t, `{"message_id":90,"chat":{"id":45,"type":"private"},"text":"agree","reply_to_story":{"id":27,"chat":{"id":-1000000000044,"type":"channel"}}}`)
	cache := entities.New()
	cache.Put(entities.Entity{Kind: entities.Channel, ID: 44, AccessHash: 301})
	dest := tl.Dynamic{Name: "inputPeerUser", Fields: map[string]any{"user_id": int64(45), "access_hash": int64(100)}}
	media := tl.Dynamic{Name: "inputMediaDice", Fields: map[string]any{"emoticon": "🎲"}}
	for _, m := range []*Message{n, b} {
		if m == nil || m.Kind != KindText || m.Story() != nil {
			t.Fatalf("reply mistaken for shared story: %+v", m)
		}
		if _, err := BuildSendMediaRequest(dest, m, media, 13); !errors.Is(err, ErrInputMedia) {
			t.Fatal("unresolved story lost", err)
		}
		req, e := BuildSendMediaRequestWithCache(dest, m, media, 13, cache)
		if e != nil {
			t.Fatal(e)
		}
		r, ok := retainedWire(t, req).Fields["reply_to"].(tl.Dynamic)
		if !ok || r.Name != "inputReplyToStory" || r.Fields["story_id"] != int32(27) {
			t.Fatal(r)
		}
		p := r.Fields["peer"].(tl.Dynamic)
		if p.Name != "inputPeerChannel" || p.Fields["channel_id"] != int64(44) || p.Fields["access_hash"] != int64(301) {
			t.Fatal(p)
		}
	}
}

func TestStoryReplyReusesOnlyCorrectPeerAndValidID(t *testing.T) {
	dest := tl.Dynamic{Name: "inputPeerUser", Fields: map[string]any{"user_id": int64(45), "access_hash": int64(100)}}
	media := tl.Dynamic{Name: "inputMediaDice", Fields: map[string]any{"emoticon": "🎲"}}
	m := Message{Reply: &ReplyInfo{StoryID: 7, PeerID: 45}}
	req, err := BuildSendMediaRequest(dest, &m, media, 303)
	if err != nil {
		t.Fatal(err)
	}
	r := retainedWire(t, req).Fields["reply_to"].(tl.Dynamic)
	if r.Name != "inputReplyToStory" || r.Fields["story_id"] != int32(7) || r.Fields["peer"].(tl.Dynamic).Fields["access_hash"] != int64(100) {
		t.Fatal(r)
	}
	for _, bad := range []*ReplyInfo{{StoryID: -1, PeerID: 45}, {StoryID: 1<<32 + 9, PeerID: 45}, {StoryID: 7}, {StoryID: 7, PeerID: 45, MessageID: 2}, {StoryID: 7, PeerID: 45, TopicID: 2}, {StoryID: 7, PeerID: 45, PollOption: []byte("a")}} {
		m.Reply = bad
		if _, err := BuildSendMediaRequest(dest, &m, media, 303); !errors.Is(err, ErrInputMedia) {
			t.Fatal(bad, err)
		}
	}
}

package runtime

import (
	"errors"
	"testing"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/tl"
)

func quotedReply(t *testing.T, cross bool) *Message {
	t.Helper()
	f := map[string]any{"reply_to_msg_id": int32(37), "quote_text": "A😀B", "quote_offset": int32(0), "quote_entities": []any{retainedValue(t, "messageEntityBold", map[string]any{"offset": int32(1), "length": int32(2)})}}
	if cross {
		f["reply_to_peer_id"] = retainedValue(t, "peerChannel", map[string]any{"channel_id": int64(83)})
	} else {
		f["forum_topic"] = true
		f["reply_to_top_id"] = int32(11)
	}
	return DecodeMTProtoMessageValue(retainedWire(t, retainedValue(t, "message", map[string]any{"id": int32(38), "peer_id": retainedValue(t, "peerChannel", map[string]any{"channel_id": int64(85)}), "reply_to": retainedValue(t, "messageReplyHeader", f), "message": "reply"})))
}
func TestReplyTargetNeverFallsBackToCurrentChat(t *testing.T) {
	m := quotedReply(t, true)
	dest := tl.Dynamic{Name: "inputPeerChannel", Fields: map[string]any{"channel_id": int64(85), "access_hash": int64(5)}}
	media := tl.Dynamic{Name: "inputMediaDice", Fields: map[string]any{"emoticon": "🎲"}}
	if _, err := BuildSendMediaRequest(dest, m, media, 110); !errors.Is(err, ErrInputMedia) {
		t.Fatal("unresolved external reply silently changed to current chat:", err)
	}
	c := entities.New()
	c.Put(entities.Entity{Kind: entities.Channel, ID: 83, AccessHash: 77})
	req, e := BuildSendMediaRequestWithCache(dest, m, media, 110, c)
	if e != nil {
		t.Fatal(e)
	}
	w := retainedWire(t, req)
	reply := w.Fields["reply_to"].(tl.Dynamic)
	target, ok := reply.Fields["reply_to_peer_id"].(tl.Dynamic)
	if !ok || target.Name != "inputPeerChannel" || target.Fields["channel_id"] != int64(83) || target.Fields["access_hash"] != int64(77) || reply.Fields["quote_offset"] != int32(0) || len(dynamicList(reply.Fields["quote_entities"])) != 1 {
		t.Fatal(reply)
	}
}
func TestForumReplyPreservesNonGeneralTopicAndQuotedFormatting(t *testing.T) {
	m := quotedReply(t, false)
	req, e := BuildSendMediaRequest(tl.Dynamic{Name: "inputPeerChannel", Fields: map[string]any{"channel_id": int64(85), "access_hash": int64(5)}}, m, tl.Dynamic{Name: "inputMediaDice", Fields: map[string]any{"emoticon": "🎲"}}, 22)
	if e != nil {
		t.Fatal(e)
	}
	r := retainedWire(t, req).Fields["reply_to"].(tl.Dynamic)
	if r.Fields["reply_to_msg_id"] != int32(37) || r.Fields["top_msg_id"] != int32(11) || r.Fields["quote_offset"] != int32(0) || len(dynamicList(r.Fields["quote_entities"])) != 1 {
		t.Fatal(r)
	}
}

func TestCopyingLocalReplyToAnotherPeerRequiresDecision(t *testing.T) {
	m := quotedReply(t, false)
	other := tl.Dynamic{Name: "inputPeerChannel", Fields: map[string]any{"channel_id": int64(84), "access_hash": int64(900)}}
	dice := tl.Dynamic{Name: "inputMediaDice", Fields: map[string]any{"emoticon": "🎲"}}
	if _, e := BuildSendMediaRequest(other, m, dice, 33); !errors.Is(e, ErrInputMedia) {
		t.Fatal(e)
	}
	m.Reply = nil
	if _, e := BuildSendMediaRequest(other, m, dice, 34); e != nil {
		t.Fatal(e)
	}
}

func TestBotExternalReplyQuoteCopyIsOwned(t *testing.T) {
	wire := []byte(`{"update_id":4,"message":{"message_id":19,"chat":{"id":7},"text":"reply","external_reply":{"chat":{"id":-1000000000083,"type":"channel"},"message_id":37},"quote":{"text":"A😀B","position":2,"entities":[{"type":"bold","offset":1,"length":2}]}}}`)
	u, e := DecodeBotUpdate(wire)
	if e != nil {
		t.Fatal(e)
	}
	r := u.Message.Reply
	if r == nil || r.PeerID != -1000000000083 || r.MessageID != 37 || r.QuotePosition == nil || *r.QuotePosition != 2 || len(r.QuoteEntities) != 1 {
		t.Fatal(r)
	}
	c := u.Copy()
	*r.QuotePosition = 4
	r.QuoteEntities[0].Raw[0] = 0
	clear(wire)
	cp := c.Message.Reply
	if *cp.QuotePosition != 2 || cp.Quote.String() != "A😀B" || cp.QuoteEntities[0].Raw[0] != '{' {
		t.Fatal(cp)
	}
}

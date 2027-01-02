package runtime

import (
	"errors"
	"testing"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func forumDestination(id int64) tl.Dynamic {
	return tl.Dynamic{Name: "inputPeerChannel", Fields: map[string]any{"channel_id": id, "access_hash": int64(55)}}
}

func topicPhoto(t *testing.T, thread int64) Message {
	t.Helper()
	bot := decodeBot(t, `{"message_id":17,"date":1,"chat":{"id":-1000000000010,"type":"supergroup"},"message_thread_id":12,"is_topic_message":true,"text":"posted in a topic, not a reply"}`)
	m := activePhoto()
	m.Chat = bot.Chat
	m.IsTopicMessage = bot.IsTopicMessage
	m.MessageThreadID = thread
	return m
}

func TestCopyMediaUsesForumTopicWithoutReply(t *testing.T) {
	msg := topicPhoto(t, 12)
	for _, group := range []bool{false, true} {
		var r tl.Dynamic
		var e error
		if group {
			r, e = BuildMultiMediaRequestWithSchema(forumDestination(10), []Message{msg, msg}, []int64{1, 2}, nil, nil)
		} else {
			r, e = BuildSendMediaRequestWithSchema(forumDestination(10), &msg, 1, nil, nil)
		}
		if e != nil {
			t.Fatal(e)
		}
		d := retainedWire(t, r)
		reply, _ := d.Fields["reply_to"].(tl.Dynamic)
		if reply.Name != "inputReplyToMessage" || reply.Fields["reply_to_msg_id"] != int32(12) || reply.Fields["top_msg_id"] != nil {
			t.Fatalf("copied to General or wrong thread: %#v", reply)
		}
	}
}

func TestCopyCheckedTopicRetainsOuterThreadAndRejectsUnnamedDestinations(t *testing.T) {
	msg := topicPhoto(t, 12)
	msg.Reply = &ReplyInfo{MessageID: 16}
	r, e := BuildSendMediaRequestWithSchema(forumDestination(10), &msg, 2, nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	reply := retainedWire(t, r).Fields["reply_to"].(tl.Dynamic)
	if reply.Fields["reply_to_msg_id"] != int32(16) || reply.Fields["top_msg_id"] != int32(12) || msg.Reply.TopicID != 0 {
		t.Fatal(reply, msg.Reply)
	}
	msg.Reply = nil
	for _, topic := range []int64{0, -1, 1 << 35, 12} {
		msg.MessageThreadID = topic
		peer := forumDestination(10)
		if topic == 12 {
			peer = forumDestination(11)
		}
		if _, e := BuildSendMediaRequestWithSchema(peer, &msg, 3, nil, nil); !errors.Is(e, ErrInputMedia) {
			t.Fatalf("unsafe topic %d accepted: %v", topic, e)
		}
	}
	msg.MessageThreadID = 1
	r, e = BuildSendMediaRequestWithSchema(forumDestination(10), &msg, 2, nil, nil)
	if e != nil || r.Fields["reply_to"] != nil {
		t.Fatal(r, e)
	}
	msg.MessageThreadID = 12
	active := shiftedMediaSchema(t, "messages.sendMedia", map[string]int{"reply_to": -1})
	if _, e = BuildSendMediaRequestWithSchema(forumDestination(10), &msg, 2, nil, active); !errors.Is(e, ErrInputMedia) {
		t.Fatal(e)
	}
}

func TestAlbumEnvelopeExaminesEveryItem(t *testing.T) {
	first := topicPhoto(t, 12)
	first.Caption = nil
	first.CaptionAboveMedia = false
	second := topicPhoto(t, 12)
	second.Reply = &ReplyInfo{MessageID: 16, Quote: telegramText("second")}
	second.Silent = true
	r, e := BuildMultiMediaRequestWithSchema(forumDestination(10), []Message{first, second}, []int64{1, 2}, nil, schema.Builtin())
	if e != nil {
		t.Fatal(e)
	}
	d := retainedWire(t, r)
	reply, ok := d.Fields["reply_to"].(tl.Dynamic)
	if !ok || reply.Fields["reply_to_msg_id"] != int32(16) || reply.Fields["top_msg_id"] != int32(12) || reply.Fields["quote_text"] != "second" || d.Fields["silent"] != true || d.Fields["invert_media"] != true {
		t.Fatal(d)
	}
	for _, alter := range []func(*Message){func(m *Message) { m.MessageThreadID = 21 }, func(m *Message) { m.Reply = &ReplyInfo{MessageID: 19} }, func(m *Message) { m.Caption = telegramText("below"); m.CaptionAboveMedia = false }} {
		other := first
		alter(&other)
		_, e := BuildMultiMediaRequestWithSchema(forumDestination(10), []Message{other, second}, []int64{3, 4}, nil, nil)
		if !errors.Is(e, ErrInputMedia) {
			t.Fatalf("conflicting album context silently accepted: %+v", other)
		}
	}
}

func TestCheckedExplicitMatchingPeerCanReuseDestination(t *testing.T) {
	m := activePhoto()
	peer := forumDestination(10)
	m.Reply = &ReplyInfo{PeerID: -1000000000010, MessageID: 56}
	r, e := BuildSendMediaRequestWithSchema(peer, &m, 1, nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	reply := retainedWire(t, r).Fields["reply_to"].(tl.Dynamic)
	target := reply.Fields["reply_to_peer_id"].(tl.Dynamic)
	if target.Fields["access_hash"] != int64(55) || target.Fields["channel_id"] != int64(10) {
		t.Fatal(target)
	}
	if _, e = BuildSendMediaRequestWithSchema(forumDestination(11), &m, 1, nil, nil); !errors.Is(e, ErrInputMedia) {
		t.Fatal(e)
	}
}

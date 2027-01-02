package runtime

import "testing"

func TestNativeServiceMessageUsesSharedDirectionAndReplyProjection(t *testing.T) {
	peer := retainedValue(t, "peerChannel", map[string]any{"channel_id": int64(45)})
	header := retainedValue(t, "messageReplyHeader", map[string]any{"reply_to_msg_id": int32(72), "reply_to_top_id": int32(50), "forum_topic": true})
	v := retainedValue(t, "messageService", map[string]any{"id": int32(80), "out": true, "silent": true, "peer_id": peer, "date": int32(12), "action": retainedValue(t, "messageActionPinMessage", nil), "reply_to": header})
	m := DecodeMTProtoMessageValue(retainedWire(t, v))
	if m == nil || m.Kind != KindService || !m.Outgoing || !m.Silent || m.Reply == nil || m.Reply.MessageID != 72 || m.Reply.TopicID != 50 || m.MessageThreadID != 50 || !m.IsTopicMessage || m.Media == nil || m.Media.Source.Name != "messageActionPinMessage" {
		t.Fatalf("service: %+v", m)
	}
}

func TestForumThreadIdentitySurvivesBothTransports(t *testing.T) {
	for _, tc := range []struct {
		name   string
		fields map[string]any
		want   int64
		forum  bool
	}{
		{"forum-root", map[string]any{"forum_topic": true, "reply_to_msg_id": int32(12)}, 12, true}, {"forum-reply", map[string]any{"forum_topic": true, "reply_to_msg_id": int32(16), "reply_to_top_id": int32(12)}, 12, true}, {"foreign-number", map[string]any{"forum_topic": true, "reply_to_msg_id": int32(12), "reply_to_peer_id": retainedValue(t, "peerChannel", map[string]any{"channel_id": int64(99)})}, 0, true}, {"nonforum-thread", map[string]any{"reply_to_msg_id": int32(16), "reply_to_top_id": int32(12)}, 12, false}, {"regular-reply", map[string]any{"reply_to_msg_id": int32(12)}, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			peer := retainedValue(t, "peerChannel", map[string]any{"channel_id": int64(10)})
			msg := retainedValue(t, "message", map[string]any{"id": int32(17), "peer_id": peer, "message": "sample", "reply_to": retainedValue(t, "messageReplyHeader", tc.fields)})
			m := DecodeMTProtoMessageValue(retainedWire(t, msg))
			if m == nil || m.MessageThreadID != tc.want || m.IsTopicMessage != tc.forum {
				t.Fatalf("msg=%+v", m)
			}
		})
	}
	b := decodeBot(t, `{"message_id":17,"date":1,"chat":{"id":-1000000000010,"type":"supergroup"},"message_thread_id":12,"is_topic_message":true,"text":"not a reply"}`)
	if b.MessageThreadID != 12 || !b.IsTopicMessage || b.Reply != nil {
		t.Fatalf("bot forum=%+v", b)
	}
	a := retainedValue(t, "messageActionTopicCreate", map[string]any{"title": "Topic", "icon_color": int32(1234)})
	msg := retainedValue(t, "messageService", map[string]any{"id": int32(17), "peer_id": retainedValue(t, "peerChannel", map[string]any{"channel_id": int64(10)}), "action": a})
	m := DecodeMTProtoMessageValue(retainedWire(t, msg))
	if m == nil || m.Kind != KindService || m.MessageThreadID != 17 || !m.IsTopicMessage || m.Reply != nil {
		t.Fatalf("native topic creation=%+v", m)
	}
}

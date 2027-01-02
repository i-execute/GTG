package runtime

import (
	"bytes"
	"errors"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func subtargetWire(t *testing.T, m *Message) (tl.Dynamic, error) {
	t.Helper()
	req, err := BuildSendMediaRequest(tl.Dynamic{Name: "inputPeerChat", Fields: map[string]any{"chat_id": int64(7)}}, m, tl.Dynamic{Name: "inputMediaDice", Fields: map[string]any{"emoticon": "🎲"}}, 123)
	if err != nil {
		return tl.Dynamic{}, err
	}
	return retainedWire(t, req).Fields["reply_to"].(tl.Dynamic), nil
}

func TestNativeReplySubtargetWire(t *testing.T) {
	for _, tc := range []struct {
		name  string
		field string
		value any
	}{{"binary poll", "poll_option", []byte{0, 255, 42}}, {"checklist", "todo_item_id", int32(21)}} {
		t.Run(tc.name, func(t *testing.T) {
			msg := retainedWire(t, retainedValue(t, "message", map[string]any{"id": int32(13), "peer_id": retainedValue(t, "peerChat", map[string]any{"chat_id": int64(7)}), "message": "agree", "reply_to": retainedValue(t, "messageReplyHeader", map[string]any{"reply_to_msg_id": int32(11), tc.field: tc.value})}))
			m := DecodeMTProtoMessageValue(msg)
			r, err := subtargetWire(t, m)
			if err != nil {
				t.Fatal(err)
			}
			if tc.field == "poll_option" {
				if !bytes.Equal(dynamicBytes(r.Fields[tc.field]), tc.value.([]byte)) {
					t.Fatal(r)
				}
			} else if r.Fields[tc.field] != tc.value {
				t.Fatal(r)
			}
		})
	}
}

func TestBotReplySubtargetWire(t *testing.T) {
	for _, tc := range []struct {
		json  string
		field string
		value any
	}{{`"reply_to_poll_option_id":"a\\b\u0000😀"`, "poll_option", []byte("a\\b\x00😀")}, {`"reply_to_checklist_task_id":21`, "todo_item_id", int32(21)}} {
		wire := []byte(`{"update_id":1,"message":{"message_id":13,"chat":{"id":-7,"type":"group"},"text":"agree","reply_to_message":{"message_id":11},` + tc.json + `}}`)
		u, err := DecodeBotUpdate(wire)
		if err != nil {
			t.Fatal(err)
		}
		c := u.Copy()
		clear(wire)
		r, err := subtargetWire(t, c.Message)
		if err != nil {
			t.Fatal(err)
		}
		if tc.field == "poll_option" {
			if !bytes.Equal(dynamicBytes(r.Fields[tc.field]), tc.value.([]byte)) {
				t.Fatal(r)
			}
		} else if r.Fields[tc.field] != tc.value {
			t.Fatal(r)
		}
	}
}

func TestUnresolvedBotReplySubtargetNeverLosesTarget(t *testing.T) {
	u, err := DecodeBotUpdate([]byte(`{"update_id":1,"message":{"message_id":13,"chat":{"id":-7},"text":"agree","reply_to_checklist_task_id":21}}`))
	if err != nil {
		t.Fatal(err)
	}
	req, e := BuildSendMediaRequest(tl.Dynamic{Name: "inputPeerChat", Fields: map[string]any{"chat_id": int64(7)}}, u.Message, tl.Dynamic{Name: "inputMediaDice", Fields: map[string]any{"emoticon": "🎲"}}, 123)
	if !errors.Is(e, ErrInputMedia) {
		t.Fatal("unresolved reply silently dropped:", req, e)
	}
}

func TestScopedReplyOwnsOptionAndRejectsImpossibleCombinations(t *testing.T) {
	id := []byte("ab")
	u := Update{Message: &Message{Reply: &ReplyInfo{MessageID: 11, PollOption: id}}}
	c := u.Copy()
	id[0] = 'x'
	req, e := BuildSendMediaRequest(tl.Dynamic{Name: "inputPeerSelf"}, c.Message, tl.Dynamic{Name: "inputMediaEmpty"}, 9)
	if e != nil {
		t.Fatal(e)
	}
	c.Message.Reply.PollOption[0] = 'q'
	if got := req.Fields["reply_to"].(tl.Dynamic).Fields["poll_option"].([]byte); string(got) != "ab" {
		t.Fatal(got)
	}
	for _, r := range []*ReplyInfo{{MessageID: 11, ChecklistTaskID: -1}, {MessageID: 11, ChecklistTaskID: 1<<32 + 9}, {MessageID: 11, ChecklistTaskID: 7, PollOption: []byte("a")}} {
		_, err := BuildSendMediaRequest(tl.Dynamic{Name: "inputPeerSelf"}, &Message{Reply: r}, tl.Dynamic{Name: "inputMediaEmpty"}, 9)
		if !errors.Is(err, ErrInputMedia) {
			t.Fatal(r, err)
		}
	}
}

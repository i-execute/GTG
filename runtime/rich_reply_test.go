package runtime

import (
	"errors"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func TestRichReplyOwnsNestedTextAndFailsOnOlderLayer(t *testing.T) {
	m := activePhoto()
	h := tl.Dynamic{Name: "messageReplyHeader", Fields: map[string]any{"reply_to_msg_id": int32(9), "quote_rich": []any{tl.Dynamic{Name: "textBold", Fields: map[string]any{"text": tl.Dynamic{Name: "textPlain", Fields: map[string]any{"text": "requested excerpt"}}}}}}}
	m.Reply = decodeMTProtoReply(h)
	owned := (Update{Message: &m}).Copy().Message
	upstream := m.Reply.QuoteRich[0].Fields["text"].(tl.Dynamic)
	upstream.Fields["text"] = "changed source"
	dst := tl.Dynamic{Name: "inputPeerSelf"}
	req, e := BuildSendMediaRequestWithSchema(dst, owned, 9, nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	owned.Reply.QuoteRich[0].Fields["text"].(tl.Dynamic).Fields["text"] = "changed projection"
	rich := retainedWire(t, req).Fields["reply_to"].(tl.Dynamic).Fields["quote_rich"].([]any)
	if text := rich[0].(tl.Dynamic).Fields["text"].(tl.Dynamic).Fields["text"]; text != "requested excerpt" {
		t.Fatal(text)
	}
	older := shiftedMediaSchema(t, "inputReplyToMessage", map[string]int{"quote_rich": -1})
	if _, e := BuildSendMediaRequestWithSchema(dst, owned, 9, nil, older); !errors.Is(e, ErrInputMedia) {
		t.Fatal(e)
	}
}

func TestUnavailableExternalReplyDoesNotBecomeANewMessage(t *testing.T) {
	for _, extra := range []string{"", `,"message_id":35`, `,"chat":{"id":-1000000000007,"type":"channel"}`} {
		m := decodeBot(t, `{"message_id":56,"chat":{"id":321},"external_reply":{"origin":{"type":"hidden_user","date":17,"sender_user_name":"sample"}`+extra+`},"dice":{"emoji":"🎲","value":2}}`)
		if m.Reply == nil || !m.Reply.Unresolved {
			t.Fatalf("expected unresolved reply, got %+v", m.Reply)
		}
		if _, e := BuildSendMediaRequestWithSchema(tl.Dynamic{Name: "inputPeerSelf"}, m, 5, nil, nil); !errors.Is(e, ErrInputMedia) {
			t.Fatal(e)
		}
	}
}

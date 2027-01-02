package runtime

import (
	"fmt"
	"testing"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func telegramWireEvent(t *testing.T, name string, fields map[string]any) Update {
	t.Helper()
	wire, err := schema.Builtin().Encode(tl.Dynamic{Name: name, Fields: fields})
	if err != nil {
		t.Fatal(err)
	}
	decoded, unknown, err := schema.Builtin().Decode(wire)
	if err != nil || unknown != nil {
		t.Fatalf("wire decode: %v %v", unknown, err)
	}
	events, err := DecodeMTProtoUpdate(decoded)
	if err != nil || len(events) != 1 {
		t.Fatalf("event %s: %v (%d updates)", name, err, len(events))
	}
	return events[0]
}

func TestTelegramWireShortMessages(t *testing.T) {
	const text = "путь C:\\temp\\file, \"цитата\"\nновая строка"
	group := telegramWireEvent(t, "updateShortChatMessage", map[string]any{"flags": int32(0), "silent": true, "id": int32(11), "from_id": int64(103), "chat_id": int64(99), "message": text, "date": int32(7), "pts": int32(2), "pts_count": int32(1), "entities": []any{tl.Dynamic{Name: "messageEntityBold", Fields: map[string]any{"offset": int32(0), "length": int32(4)}}}})
	if group.Message == nil || !ChatID(-99)(group) || !UserID(103)(group) || !group.Message.Silent || group.Message.Text.String() != text || len(group.Message.Entities) != 1 {
		t.Fatalf("short group = %+v", group.Message)
	}
	private := telegramWireEvent(t, "updateShortMessage", map[string]any{"flags": int32(0), "out": true, "id": int32(12), "user_id": int64(99), "message": "out", "date": int32(8), "pts": int32(3), "pts_count": int32(1)})
	if !ChatID(99)(private) || UserID(99)(private) || private.Message == nil || !private.Message.Outgoing {
		t.Fatalf("short outgoing = %+v", private.Message)
	}
}

func TestTelegramWireMTProtoReactionText(t *testing.T) {
	e := telegramWireEvent(t, "updateMessageReactions", map[string]any{"flags": int32(0), "peer": tl.Dynamic{Name: "peerUser", Fields: map[string]any{"user_id": int64(29)}}, "msg_id": int32(31), "reactions": tl.Dynamic{Name: "messageReactions", Fields: map[string]any{"flags": int32(0), "results": []any{tl.Dynamic{Name: "reactionCount", Fields: map[string]any{"flags": int32(0), "reaction": tl.Dynamic{Name: "reactionEmoji", Fields: map[string]any{"emoticon": "🔥"}}, "count": int32(1)}}, tl.Dynamic{Name: "reactionCount", Fields: map[string]any{"flags": int32(0), "reaction": tl.Dynamic{Name: "reactionPaid", Fields: map[string]any{}}, "count": int32(2)}}}}}})
	if e.Reactions == nil || fmt.Sprint(e.Reactions.Emojis) != "[🔥 paid]" || e.UserID() != 0 {
		t.Fatalf("reaction = %+v", e.Reactions)
	}
}

func TestTelegramBotMemberTransition(t *testing.T) {
	for _, tc := range []struct {
		prev, next string
		join, left bool
	}{
		{`"status":"left"`, `"status":"member"`, true, false},
		{`"status":"member"`, `"status":"administrator"`, false, false},
		{`"status":"restricted","is_member":true`, `"status":"kicked"`, false, true},
		{`"status":"restricted","is_member":false`, `"status":"restricted","is_member":true`, true, false},
		{`"status":"member"`, `"status":"unknown_future_status"`, false, false},
	} {
		body := fmt.Sprintf(`{"update_id":4,"chat_member":{"chat":{"id":-5,"type":"group"},"from":{"id":13,"first_name":"admin","is_bot":false},"date":1,"old_chat_member":{"user":{"id":8},%s},"new_chat_member":{"user":{"id":8},%s}}}`, tc.prev, tc.next)
		e, err := DecodeBotUpdate([]byte(body))
		if err != nil {
			t.Fatal(err)
		}
		if m := e.ChatMember; m == nil || m.UserID != 8 || m.Joined != tc.join || m.Left != tc.left || !UserID(13)(e) || !ChatID(-5)(e) {
			t.Fatalf("%s -> %s: %+v", tc.prev, tc.next, m)
		}
	}
}

func TestTelegramWireMemberTransition(t *testing.T) {
	a := tl.Dynamic{Name: "chatParticipant", Fields: map[string]any{"flags": int32(0), "user_id": int64(8), "inviter_id": int64(13), "date": int32(1)}}
	b := tl.Dynamic{Name: "chatParticipantAdmin", Fields: map[string]any{"flags": int32(0), "user_id": int64(8), "inviter_id": int64(13), "date": int32(1)}}
	e := telegramWireEvent(t, "updateChatParticipant", map[string]any{"flags": int32(3), "chat_id": int64(5), "actor_id": int64(13), "user_id": int64(8), "date": int32(1), "qts": int32(1), "prev_participant": a, "new_participant": b})
	if m := e.ChatMember; m == nil || m.Joined || m.Left || m.UserID != 8 || !UserID(13)(e) || !ChatID(-5)(e) {
		t.Fatalf("promoted = %+v", m)
	}
}

func TestTelegramWireChosenInline(t *testing.T) {
	const query = "через \"поиск\""
	e := telegramWireEvent(t, "updateBotInlineSend", map[string]any{"flags": int32(0), "user_id": int64(73), "query": query, "id": "file-7"})
	if r := e.ChosenInlineResult; r == nil || r.Query.String() != query || r.ResultID.String() != "file-7" || !UserID(73)(e) {
		t.Fatalf("chosen = %+v", r)
	}
}

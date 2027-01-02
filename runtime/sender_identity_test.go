package runtime

import (
	"github.com/i-execute/GTG/tl"
	"testing"
)

func TestChatSenderIsNotProjectedAsAnActingUser(t *testing.T) {
	raw := []byte(`{"update_id":18,"message":{"message_id":19,"date":2,"chat":{"id":-1000000000041,"type":"supergroup"},"from":{"id":1087968824,"is_bot":true,"first_name":"Group"},"sender_chat":{"id":-1000000000041,"type":"supergroup","title":"Admin group"},"text":"posted"}}`)
	u, e := DecodeBotUpdate(raw)
	if e != nil {
		t.Fatal(e)
	}
	if u.UserID() != 0 || UserID(1087968824)(u) {
		t.Fatal("compatibility placeholder was treated as acting user", u.UserID())
	}

	m := u.Message
	if m.From == nil || m.From.ID != 1087968824 || m.SenderChat == nil || m.SenderChat.ID != m.Chat.ID {
		t.Fatal(m)
	}
	c := u.Copy()
	clear(raw)
	m.SenderChat.Title[0] = '?'
	if c.Message.SenderChat.Title.String() != "Admin group" {
		t.Fatal("sender chat aliased raw")
	}
	cb := Update{CallbackQuery: &CallbackQuery{From: User{ID: 91}, Message: c.Message}}
	if cb.UserID() != 91 {
		t.Fatalf("clicked button actor confused with message sender: %d", cb.UserID())
	}
}
func TestNativeChatSenderDistinguishedFromPrivateAndAnonymousUsers(t *testing.T) {
	peer := func(id int64) tl.Dynamic { return retainedValue(t, "peerChannel", map[string]any{"channel_id": id}) }
	for _, tc := range []struct {
		name     string
		chat     tl.Dynamic
		from     any
		post     bool
		user, as int64
		typ      string
	}{
		{"anon-supergroup", peer(41), peer(41), false, 0, -1000000000041, "supergroup"},
		{"as-other-channel", peer(41), peer(54), false, 0, -1000000000054, "channel"},
		{"unsigned-channel-post", peer(41), nil, true, 0, -1000000000041, "channel"},
		{"channel-post-with-human", peer(41), retainedValue(t, "peerUser", map[string]any{"user_id": int64(72)}), true, 72, 0, ""},
		{"private", retainedValue(t, "peerUser", map[string]any{"user_id": int64(71)}), nil, false, 71, 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := map[string]any{"id": int32(12), "peer_id": tc.chat, "message": "sample", "post": tc.post}
			if tc.from != nil {
				f["from_id"] = tc.from
			}
			m := DecodeMTProtoMessageValue(retainedWire(t, retainedValue(t, "message", f)))
			u := Update{Message: m}
			if u.UserID() != tc.user {
				t.Fatalf("actor=%d want=%d", u.UserID(), tc.user)
			}
			if tc.as == 0 {
				if m.SenderChat != nil {
					t.Fatalf("false chat attribution: %+v", m.SenderChat)
				}
			} else if m.SenderChat == nil || m.SenderChat.ID != tc.as || m.SenderChat.Type.String() != tc.typ {
				t.Fatalf("sender chat=%+v", m.SenderChat)
			}
		})
	}
}

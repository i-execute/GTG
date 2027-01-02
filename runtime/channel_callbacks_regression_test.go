package runtime

import (
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"testing"
)

func wireUpdate(t *testing.T, v tl.Dynamic) Update {
	t.Helper()
	b, e := schema.Builtin().Encode(v)
	if e != nil {
		t.Fatal(e)
	}
	d, _, e := schema.Builtin().Decode(b)
	if e != nil {
		t.Fatal(e)
	}
	list, e := DecodeMTProtoUpdate(d)
	if e != nil || len(list) != 1 {
		t.Fatalf("%s: %#v %v", v.Name, list, e)
	}
	return list[0]
}
func TestBroadcastPostsAndSupergroupMessagesRouteSeparately(t *testing.T) {
	for _, post := range []bool{false, true} {
		for _, edit := range []bool{false, true} {
			kind := "updateNewChannelMessage"
			if edit {
				kind = "updateEditChannelMessage"
			}
			m := fakeMT(t, "message", map[string]any{"peer_id": fakeMT(t, "peerChannel", map[string]any{"channel_id": int64(8123)}), "id": int32(9), "post": post, "date": int32(10), "message": "sample"})
			u := wireUpdate(t, fakeMT(t, kind, map[string]any{"message": m, "pts": int32(1), "pts_count": int32(1)}))
			msg := u.PrimaryMessage()
			if msg == nil || msg.Chat.ID != -1000000008123 || (u.ChannelPost != nil) != (post && !edit) || (u.EditedChannelPost != nil) != (post && edit) || (u.Message != nil) != (!post && !edit) || (u.EditedMessage != nil) != (!post && edit) {
				t.Fatalf("post=%v edit=%v wrong event %+v", post, edit, u)
			}
			if post && msg.Chat.Type.String() != "channel" || !post && msg.Chat.Type.String() != "supergroup" {
				t.Fatalf("wrong chat type %s", msg.Chat.Type)
			}
		}
	}
}
func TestInlineAndBusinessCallbacksReachRouter(t *testing.T) {
	inline := fakeMT(t, "inputBotInlineMessageID64", map[string]any{"dc_id": int32(5), "owner_id": int64(8293), "id": int32(11), "access_hash": int64(9)})
	u := wireUpdate(t, fakeMT(t, "updateInlineBotCallbackQuery", map[string]any{"user_id": int64(9), "query_id": int64(999), "msg_id": inline, "chat_instance": int64(121), "data": []byte("answer")}))
	if u.CallbackQuery == nil || u.CallbackQuery.Message != nil || u.UserID() != 9 || u.CallbackQuery.ID.String() != "999" || string(u.CallbackQuery.Data) != "answer" {
		t.Fatal(u)
	}
	m := fakeMT(t, "message", map[string]any{"peer_id": fakeMT(t, "peerUser", map[string]any{"user_id": int64(12)}), "id": int32(19), "date": int32(47), "message": "feedback"})
	b := wireUpdate(t, fakeMT(t, "updateBusinessBotCallbackQuery", map[string]any{"user_id": int64(29), "query_id": int64(1999), "message": m, "chat_instance": int64(121), "connection_id": "sales", "data": []byte("answer")}))
	if b.CallbackQuery == nil || b.PrimaryMessage().ID != 19 || b.UserID() != 29 || !ChatID(12)(b) {
		t.Fatal(b)
	}
}
func TestCallbackPayloadAndTypedInlineTargetRemainIntact(t *testing.T) {
	for _, raw := range [][]byte{[]byte(`quote" and reverse\slash`), {0xff, '\\', 0x1}} {
		id := fakeMT(t, "inputBotInlineMessageID", map[string]any{"dc_id": int32(2), "id": int64(33), "access_hash": int64(5)})
		u := wireUpdate(t, fakeMT(t, "updateInlineBotCallbackQuery", map[string]any{"query_id": int64(9), "user_id": int64(2), "msg_id": id, "data": raw, "chat_instance": int64(18)}))
		c := u.Copy()
		u.CallbackQuery.MTProtoInlineID.Fields["dc_id"] = int32(8)
		if string(c.CallbackQuery.Payload()) != string(raw) || c.CallbackQuery.MTProtoInlineID.Fields["dc_id"] != int32(2) || !c.CallbackQuery.ChatInstance.Equal("18") {
			t.Fatal(c.CallbackQuery)
		}
	}
	u, e := DecodeBotUpdate([]byte(`{"update_id":1,"callback_query":{"id":"123","from":{"id":2},"chat_instance":"18","data":"quote\" and reverse\\slash"}}`))
	if e != nil || string(u.CallbackQuery.Payload()) != `quote" and reverse\slash` {
		t.Fatal(e, u.CallbackQuery)
	}
}
func TestChannelDeletionKeepsKnownChatIdentity(t *testing.T) {
	u := wireUpdate(t, fakeMT(t, "updateDeleteChannelMessages", map[string]any{"channel_id": int64(81), "messages": []any{int32(9)}, "pts": int32(4), "pts_count": int32(1)}))
	if !ChatID(-1000000000081)(u.Copy()) || ChatID(-1000000000082)(u) {
		t.Fatal(u)
	}
}

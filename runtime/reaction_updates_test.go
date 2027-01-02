package runtime

import (
	"github.com/i-execute/GTG/tl"
	"reflect"
	"testing"
)

func TestReactionChangesRetainIdentityAndAnonymousActor(t *testing.T) {
	b, e := DecodeBotUpdate([]byte(`{"update_id":8,"message_reaction":{"chat":{"id":-5,"type":"group"},"message_id":88,"actor_chat":{"id":-1000000000029,"type":"channel"},"date":6,"old_reaction":[{"type":"emoji","emoji":"x"}],"new_reaction":[{"type":"custom_emoji","custom_emoji_id":"9007199254740993"}]}}`))
	if e != nil {
		t.Fatal(e)
	}
	mt := wireUpdate(t, fakeMT(t, "updateBotMessageReaction", map[string]any{"peer": tl.Dynamic{Name: "peerChat", Fields: map[string]any{"chat_id": int64(5)}}, "actor": tl.Dynamic{Name: "peerChannel", Fields: map[string]any{"channel_id": int64(29)}}, "msg_id": int32(88), "date": int32(6), "qts": int32(2), "old_reactions": []any{tl.Dynamic{Name: "reactionEmoji", Fields: map[string]any{"emoticon": "x"}}}, "new_reactions": []any{tl.Dynamic{Name: "reactionCustomEmoji", Fields: map[string]any{"document_id": int64(9007199254740993)}}}}))
	for _, u := range []Update{b, mt} {
		r := u.Reactions
		if r == nil || r.ActorChat.ID != -1000000000029 || r.Date != 6 || r.Chat.ID != -5 || r.MessageID != 88 || u.UserID() != 0 || len(r.Old) != 1 || r.Old[0].Emoji != "x" || r.New[0].CustomEmojiID != "9007199254740993" {
			t.Fatal(r)
		}
		copied := u.Copy()
		r.New[0].CustomEmojiID = "replaced"
		if copied.Reactions.New[0].CustomEmojiID != "9007199254740993" {
			t.Fatal("borrowed reactions")
		}
	}
}
func TestReactionCountsDoNotInventActorOrIndividualChange(t *testing.T) {
	b, e := DecodeBotUpdate([]byte(`{"update_id":7,"message_reaction_count":{"chat":{"id":6,"type":"private"},"message_id":1,"date":9,"reactions":[{"type":{"type":"paid"},"total_count":374}]}}`))
	if e != nil {
		t.Fatal(e)
	}
	mt := wireUpdate(t, fakeMT(t, "updateBotMessageReactions", map[string]any{"peer": tl.Dynamic{Name: "peerUser", Fields: map[string]any{"user_id": int64(6)}}, "msg_id": int32(1), "date": int32(9), "reactions": []any{tl.Dynamic{Name: "reactionCount", Fields: map[string]any{"count": int32(374), "reaction": tl.Dynamic{Name: "reactionPaid"}}}}}))
	for _, u := range []Update{b, mt} {
		if u.Kind() != KindReactions || u.UserID() != 0 || len(u.Reactions.New) != 0 || !reflect.DeepEqual(u.Reactions.Counts, []ReactionCount{{Reaction{Type: "paid"}, 374}}) {
			t.Fatal(u)
		}
	}
}

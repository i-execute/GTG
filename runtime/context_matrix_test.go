package runtime

import (
	"context"
	"testing"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/tl"
)

func TestContextMatrixBot(t *testing.T) {
	cases := []struct {
		name  string
		json  string
		check func(t *testing.T, update Update)
	}{
		{
			name: "group-message",
			json: `{"update_id":1,"message":{"message_id":10,"date":100,"chat":{"id":-42,"type":"group","title":"G"},"from":{"id":9,"first_name":"A","is_bot":false},"text":"hi"}}`,
			check: func(t *testing.T, update Update) {
				if update.Message == nil || update.Message.Chat.Type.String() != "group" {
					t.Fatalf("group message missing: %+v", update.Message)
				}
				if update.Kind()&KindMessage == 0 {
					t.Fatal("kind message missing")
				}
			},
		},
		{
			name: "edited-message",
			json: `{"update_id":2,"edited_message":{"message_id":11,"date":101,"chat":{"id":42,"type":"private"},"text":"new"}}`,
			check: func(t *testing.T, update Update) {
				if update.EditedMessage == nil || update.EditedMessage.Text.String() != "new" {
					t.Fatalf("edited missing: %+v", update.EditedMessage)
				}
				if update.Kind()&KindEditedMessage == 0 {
					t.Fatal("kind edited missing")
				}
			},
		},
		{
			name: "message-reaction",
			json: `{"update_id":3,"message_reaction":{"chat":{"id":42,"type":"private"},"message_id":12,"new_reaction":[{"type":"emoji","emoji":"👍"}]}}`,
			check: func(t *testing.T, update Update) {
				if update.Reactions == nil || update.Reactions.MessageID != 12 || len(update.Reactions.Emojis) != 1 || update.Reactions.Emojis[0] != "👍" {
					t.Fatalf("reactions missing: %+v", update.Reactions)
				}
				if update.Kind()&KindReactions == 0 {
					t.Fatal("kind reactions missing")
				}
			},
		},
		{
			name: "callback",
			json: `{"update_id":4,"callback_query":{"id":"c1","from":{"id":9,"first_name":"A","is_bot":false},"message":{"message_id":13,"date":102,"chat":{"id":42,"type":"private"}},"data":"payload"}}`,
			check: func(t *testing.T, update Update) {
				if update.CallbackQuery == nil || update.CallbackQuery.Data.String() != "payload" {
					t.Fatalf("callback missing: %+v", update.CallbackQuery)
				}
				if update.Kind()&KindCallbackQuery == 0 {
					t.Fatal("kind callback missing")
				}
			},
		},
		{
			name: "inline",
			json: `{"update_id":5,"inline_query":{"id":"i1","from":{"id":9,"first_name":"A","is_bot":false},"query":"find","offset":""}}`,
			check: func(t *testing.T, update Update) {
				if update.InlineQuery == nil || update.InlineQuery.Query.String() != "find" {
					t.Fatalf("inline missing: %+v", update.InlineQuery)
				}
				if update.Kind()&KindInlineQuery == 0 {
					t.Fatal("kind inline missing")
				}
			},
		},
		{
			name: "chat-member",
			json: `{"update_id":6,"chat_member":{"chat":{"id":42,"type":"private"},"from":{"id":1,"first_name":"B","is_bot":true},"new_chat_member":{"user":{"id":9,"first_name":"A","is_bot":false},"status":"member"}}}`,
			check: func(t *testing.T, update Update) {
				if update.ChatMember == nil {
					t.Fatalf("chat member missing")
				}
				if update.Kind()&KindChatMember == 0 {
					t.Fatal("kind chat member missing")
				}
			},
		},
	}
	router := NewRouter()
	routed := map[string]bool{}
	for _, kind := range []Kind{KindMessage, KindEditedMessage, KindCallbackQuery, KindInlineQuery, KindChatMember} {
		kind := kind
		if _, err := router.Handle(0, 0, func(ctx context.Context, update Update) error {
			routed[kindName(kind)] = true
			return nil
		}, Type(kind)); err != nil {
			t.Fatal(err)
		}
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			update, err := DecodeBotUpdate([]byte(item.json))
			if err != nil {
				t.Fatal(err)
			}
			item.check(t, update)
			if err := router.Dispatch(context.Background(), update); err != nil {
				t.Fatalf("dispatch: %v", err)
			}
		})
	}
	if !routed["message"] || !routed["edited"] || !routed["callback"] || !routed["inline"] || !routed["chat-member"] {
		t.Fatalf("routes not hit: %v", routed)
	}
}

func kindName(kind Kind) string {
	switch kind {
	case KindMessage:
		return "message"
	case KindEditedMessage:
		return "edited"
	case KindCallbackQuery:
		return "callback"
	case KindInlineQuery:
		return "inline"
	case KindChatMember:
		return "chat-member"
	case KindDeleted:
		return "deleted"
	case KindReactions:
		return "reactions"
	default:
		return "other"
	}
}

func fakeMT(t *testing.T, name string, overrides map[string]any) tl.Dynamic {
	t.Helper()
	value, err := bootstrap.FakeDynamic(name, overrides)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return value
}

func TestContextMatrixMTProto(t *testing.T) {
	peer := fakeMT(t, "peerUser", map[string]any{"user_id": int64(9)})
	channelPeer := fakeMT(t, "peerChannel", map[string]any{"channel_id": int64(77)})
	channelMessage := fakeMT(t, "message", map[string]any{
		"id": int32(11), "date": int32(101), "message": "post", "peer_id": channelPeer, "post": true,
	})
	edited := fakeMT(t, "message", map[string]any{
		"id": int32(12), "date": int32(102), "message": "edited", "peer_id": peer,
	})

	cases := []struct {
		name  string
		value tl.Dynamic
		check func(t *testing.T, updates []Update)
	}{
		{
			name:  "new-channel-message",
			value: fakeMT(t, "updateNewChannelMessage", map[string]any{"message": channelMessage, "pts": int32(5), "pts_count": int32(1)}),
			check: func(t *testing.T, updates []Update) {
				if len(updates) != 1 || updates[0].ChannelPost == nil || updates[0].ChannelPost.Chat.ID == 0 {
					t.Fatalf("channel post missing: %+v", updates)
				}
			},
		},
		{
			name:  "edit-message",
			value: fakeMT(t, "updateEditMessage", map[string]any{"message": edited, "pts": int32(6), "pts_count": int32(1)}),
			check: func(t *testing.T, updates []Update) {
				if len(updates) != 1 || updates[0].EditedMessage == nil || updates[0].EditedMessage.Text.String() != "edited" {
					t.Fatalf("edit missing: %+v", updates)
				}
				if updates[0].Kind()&KindEditedMessage == 0 {
					t.Fatal("kind edited missing")
				}
			},
		},
		{
			name:  "delete-messages",
			value: fakeMT(t, "updateDeleteMessages", map[string]any{"messages": []any{int32(5), int32(6)}, "pts": int32(7), "pts_count": int32(2)}),
			check: func(t *testing.T, updates []Update) {
				if len(updates) != 1 || len(updates[0].DeletedMessages) != 2 {
					t.Fatalf("deleted missing: %+v", updates)
				}
				if updates[0].Kind()&KindDeleted == 0 {
					t.Fatal("kind deleted missing")
				}
			},
		},
		{
			name: "message-reactions",
			value: fakeMT(t, "updateMessageReactions", map[string]any{
				"peer":   peer,
				"msg_id": int32(10),
				"reactions": fakeMT(t, "messageReactions", map[string]any{
					"results": []any{fakeMT(t, "reactionCount", map[string]any{
						"reaction": fakeMT(t, "reactionEmoji", map[string]any{"emoticon": "🔥"}),
						"count":    int32(1),
					})},
				}),
			}),
			check: func(t *testing.T, updates []Update) {
				if len(updates) != 1 || updates[0].Reactions == nil || updates[0].Reactions.MessageID != 10 || len(updates[0].Reactions.Emojis) != 1 {
					t.Fatalf("reactions missing: %+v", updates)
				}
				if updates[0].Kind()&KindReactions == 0 {
					t.Fatal("kind reactions missing")
				}
			},
		},
		{
			name: "callback",
			value: fakeMT(t, "updateBotCallbackQuery", map[string]any{
				"query_id": int64(9), "user_id": int64(4), "peer": peer, "msg_id": int32(13),
				"chat_instance": int64(1), "data": []byte("cb"),
			}),
			check: func(t *testing.T, updates []Update) {
				if len(updates) != 1 || updates[0].CallbackQuery == nil || updates[0].CallbackQuery.Data.String() != "cb" {
					t.Fatalf("callback missing: %+v", updates)
				}
				if updates[0].Kind()&KindCallbackQuery == 0 {
					t.Fatal("kind callback missing")
				}
			},
		},
		{
			name: "inline",
			value: fakeMT(t, "updateBotInlineQuery", map[string]any{
				"query_id": int64(8), "user_id": int64(4), "query": "find", "offset": "",
			}),
			check: func(t *testing.T, updates []Update) {
				if len(updates) != 1 || updates[0].InlineQuery == nil || updates[0].InlineQuery.Query.String() != "find" {
					t.Fatalf("inline missing: %+v", updates)
				}
				if updates[0].Kind()&KindInlineQuery == 0 {
					t.Fatal("kind inline missing")
				}
			},
		},
		{
			name: "chat-participant",
			value: fakeMT(t, "updateChatParticipant", map[string]any{
				"chat_id": int64(777), "date": int32(100), "actor_id": int64(1), "user_id": int64(9),
				"qts": int32(1),
				"new_participant": fakeMT(t, "chatParticipant", map[string]any{
					"user_id": int64(9), "date": int32(100),
				}),
			}),
			check: func(t *testing.T, updates []Update) {
				if len(updates) != 1 || updates[0].ChatMember == nil || updates[0].ChatMember.UserID != 9 || !updates[0].ChatMember.Joined {
					t.Fatalf("participant missing: %+v", updates)
				}
				if updates[0].Kind()&KindChatMember == 0 {
					t.Fatal("kind chat member missing")
				}
			},
		},
	}
	router := NewRouter()
	routed := map[string]bool{}
	for _, kind := range []Kind{KindChannelPost, KindEditedMessage, KindDeleted, KindReactions, KindCallbackQuery, KindInlineQuery, KindChatMember} {
		kind := kind
		if _, err := router.Handle(0, 0, func(ctx context.Context, update Update) error {
			routed[kindName(kind)] = true
			return nil
		}, Type(kind)); err != nil {
			t.Fatal(err)
		}
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			updates, err := DecodeMTProtoUpdate(item.value)
			if err != nil {
				t.Fatal(err)
			}
			item.check(t, updates)
			for _, update := range updates {
				if err := router.Dispatch(context.Background(), update); err != nil {
					t.Fatalf("dispatch: %v", err)
				}
			}
		})
	}
	for _, key := range []string{"edited", "deleted", "reactions", "callback", "inline", "chat-member"} {
		if !routed[key] {
			t.Fatalf("route %s not hit: %v", key, routed)
		}
	}
}

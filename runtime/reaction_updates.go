package runtime

import (
	"github.com/i-execute/GTG/tl"
	"strconv"
)

type Reaction struct {
	Type          string
	Emoji         string
	CustomEmojiID string
}
type ReactionCount struct {
	Reaction Reaction
	Total    int64
}

func (r Reaction) label() string {
	switch r.Type {
	case "emoji":
		return r.Emoji
	case "custom_emoji":
		return "custom"
	case "paid":
		return "paid"
	}
	return ""
}
func botReaction(raw []byte) (Reaction, bool) {
	r := Reaction{Type: stringField(raw, "type").String()}
	switch r.Type {
	case "emoji":
		r.Emoji = stringField(raw, "emoji").String()
		return r, r.Emoji != ""
	case "custom_emoji":
		r.CustomEmojiID = stringField(raw, "custom_emoji_id").String()
		return r, r.CustomEmojiID != ""
	case "paid":
		return r, true
	}
	return Reaction{}, false
}
func mtReaction(v tl.Dynamic) (Reaction, bool) {
	switch v.Name {
	case "reactionEmoji":
		text, ok := v.Fields["emoticon"].(string)
		return Reaction{Type: "emoji", Emoji: text}, ok && text != ""
	case "reactionCustomEmoji":
		id, ok := dynamicInt64(v.Fields["document_id"])
		return Reaction{Type: "custom_emoji", CustomEmojiID: strconv.FormatInt(id, 10)}, ok && id > 0
	case "reactionPaid":
		return Reaction{Type: "paid"}, true
	}
	return Reaction{}, false
}
func (r *MessageReactions) collect(v Reaction) {
	r.Emojis = append(r.Emojis, v.label())
	r.New = append(r.New, v)
}
func (r *MessageReactions) count(v Reaction, n int64) {
	r.Emojis = append(r.Emojis, v.label())
	r.Counts = append(r.Counts, ReactionCount{v, n})
}

func decodeMTReactionUpdate(v tl.Dynamic) *MessageReactions {
	r := &MessageReactions{Chat: dynamicChat(v.Fields["peer"])}
	n, ok := dynamicInt64(v.Fields["msg_id"])
	if !ok || n <= 0 || n > 1<<31-1 || r.Chat.ID == 0 {
		return nil
	}
	r.MessageID = int32(n)
	r.Date, _ = dynamicInt64(v.Fields["date"])
	if v.Name == "updateBotMessageReaction" {
		actor, ok := v.Fields["actor"].(tl.Dynamic)
		if !ok {
			return nil
		}
		if actor.Name == "peerUser" {
			r.ActorUserID = dynamicUser(actor).ID
		} else {
			r.ActorChat = dynamicChat(actor)
		}
		for _, item := range dynamicList(v.Fields["old_reactions"]) {
			if value, ok := mtReaction(item); ok {
				r.Old = append(r.Old, value)
			}
		}
		for _, item := range dynamicList(v.Fields["new_reactions"]) {
			if value, ok := mtReaction(item); ok {
				r.collect(value)
			}
		}
		return r
	}
	raw := v.Fields["reactions"]
	if value, ok := raw.(tl.Dynamic); ok {
		raw = value.Fields["results"]
	}
	for _, item := range dynamicList(raw) {
		reaction, _ := item.Fields["reaction"].(tl.Dynamic)
		kind, ok := mtReaction(reaction)
		count, has := dynamicInt64(item.Fields["count"])
		if ok && has && count >= 0 {
			r.count(kind, count)
		}
	}
	return r
}

func decodeBotMessageReaction(data []byte) *MessageReactions {
	r := &MessageReactions{Raw: data}
	if v, ok := objectField(data, "chat"); ok {
		r.Chat = decodeChat(v)
	}
	if v, ok := objectField(data, "message_id"); ok {
		n, _ := integer(v)
		if n <= 0 || n > 1<<31-1 {
			return nil
		}
		r.MessageID = int32(n)
	}
	if v, ok := objectField(data, "date"); ok {
		r.Date, _ = integer(v)
	}
	if actor, ok := objectField(data, "user"); ok {
		r.ActorUserID = decodeUser(actor).ID
	}
	if actor, ok := objectField(data, "actor_chat"); ok {
		r.ActorChat = decodeChat(actor)
	}
	if raw, ok := objectField(data, "old_reaction"); ok {
		for _, item := range scanArray(raw) {
			if v, ok := botReaction(item); ok {
				r.Old = append(r.Old, v)
			}
		}
	}
	if raw, ok := objectField(data, "new_reaction"); ok {
		for _, item := range scanArray(raw) {
			if v, ok := botReaction(item); ok {
				r.collect(v)
			}
		}
	}
	if raw, ok := objectField(data, "reactions"); ok {
		for _, item := range scanArray(raw) {
			typ, _ := objectField(item, "type")
			cnt, _ := objectField(item, "total_count")
			n, ok := integer(cnt)
			v, known := botReaction(typ)
			if known && ok && n >= 0 {
				r.count(v, n)
			}
		}
	}
	return r
}

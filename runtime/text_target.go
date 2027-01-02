package runtime

import (
	"context"
	"math"

	"github.com/i-execute/GTG/botapi"
	"github.com/i-execute/GTG/tl"
)

type ReplyTarget struct {
	ChatID    int64
	MessageID int64
	TopicID   int64
}

func (t ReplyTarget) validReply() bool {
	return t.ChatID != 0 && t.MessageID > 0 && t.MessageID <= math.MaxInt32 && t.TopicID >= 0 && t.TopicID <= math.MaxInt32
}

func validTopic(chatID, topicID int64) bool {
	return chatID != 0 && topicID > 0 && topicID <= math.MaxInt32
}

func (t ReplyTarget) applyBot(p botapi.Params) {
	if t.TopicID > 1 {
		p["message_thread_id"] = t.TopicID
	}
	if t.MessageID != 0 {
		p["reply_parameters"] = map[string]any{"message_id": t.MessageID, "allow_sending_without_reply": false}
	}
}
func (t ReplyTarget) nativeReply() (tl.Dynamic, bool) {
	id := t.MessageID
	if id == 0 {
		if t.TopicID <= 1 {
			return tl.Dynamic{}, false
		}
		id = t.TopicID
	}
	fields := map[string]any{"reply_to_msg_id": int32(id)}
	if t.TopicID > 1 && t.TopicID != id {
		fields["top_msg_id"] = int32(t.TopicID)
	}
	return tl.Dynamic{Name: "inputReplyToMessage", Fields: fields}, true
}

func (x *Client) SendToTopic(ctx context.Context, chatID, topicID int64, text FormattedText) (botapi.Result, error) {
	if !validTopic(chatID, topicID) {
		return botapi.Result{}, ErrClient
	}
	return x.sendText(ctx, ReplyTarget{ChatID: chatID, TopicID: topicID}, text)
}

func (x *Client) ReplyToMessage(ctx context.Context, target ReplyTarget, text FormattedText) (botapi.Result, error) {
	if !target.validReply() {
		return botapi.Result{}, ErrClient
	}
	return x.sendText(ctx, target, text)
}

func (x *MTProtoAdapter) SendToTopic(ctx context.Context, chatID, topicID int64, text FormattedText) error {
	if !validTopic(chatID, topicID) {
		return ErrMTProto
	}
	return x.sendText(ctx, ReplyTarget{ChatID: chatID, TopicID: topicID}, text)
}

func (x *MTProtoAdapter) ReplyToMessage(ctx context.Context, target ReplyTarget, text FormattedText) error {
	if !target.validReply() {
		return ErrMTProto
	}
	return x.sendText(ctx, target, text)
}

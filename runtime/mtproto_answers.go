package runtime

import (
	"context"
	"strconv"
	"time"

	"github.com/i-execute/GTG/tl"
)

func (x *MTProtoAdapter) queryAnswer(ctx context.Context, method string, fields map[string]any) (bool, error) {
	if x == nil || x.caller == nil || ctx == nil {
		return false, ErrMTProto
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	response, err := x.sendChecked(ctx, tl.Dynamic{Name: method, Fields: fields})
	if err != nil {
		return false, err
	}
	switch response.Name {
	case "boolTrue":
		return true, nil
	case "boolFalse":
		return false, nil
	default:
		return false, ErrMTProto
	}
}

func mtQueryID(identifier Bytes) (int64, error) {
	id, err := strconv.ParseInt(identifier.String(), 10, 64)
	if err != nil || id == 0 {
		return 0, ErrTransport
	}
	return id, nil
}

func (x *MTProtoAdapter) AnswerCallback(ctx context.Context, identifier Bytes, text string, alert bool) (bool, error) {
	if !validCallbackText(text) {
		return false, ErrClient
	}
	id, err := mtQueryID(identifier)
	if err != nil {
		return false, err
	}
	fields := map[string]any{"query_id": id, "cache_time": int32(0)}
	if text != "" {
		fields["message"] = text
	}
	if alert {
		fields["alert"] = true
	}
	return x.queryAnswer(ctx, "messages.setBotCallbackAnswer", fields)
}

func (x *MTProtoAdapter) AnswerInline(ctx context.Context, identifier Bytes, results []InlineResult, cache time.Duration) (bool, error) {
	return x.AnswerInlinePage(ctx, identifier, results, InlinePageOptions{CacheTime: cache, Scope: InlineCacheShared})
}

func (x *MTProtoAdapter) AnswerInlinePage(ctx context.Context, identifier Bytes, results []InlineResult, options InlinePageOptions) (bool, error) {
	id, err := mtQueryID(identifier)
	if err != nil {
		return false, err
	}
	if !options.valid(results) {
		return false, ErrClient
	}
	values := make([]any, 0, len(results))
	for _, r := range results {
		fields := map[string]any{"type": "article", "id": r.ID, "title": r.Title, "send_message": tl.Dynamic{Name: "inputBotInlineMessageText", Fields: map[string]any{"message": r.Text}}}
		if r.Description != "" {
			fields["description"] = r.Description
		}
		if r.URL != "" {
			fields["url"] = r.URL
		}
		values = append(values, tl.Dynamic{Name: "inputBotInlineResult", Fields: fields})
	}
	fields := map[string]any{"query_id": id, "results": values, "cache_time": int32(options.CacheTime / time.Second)}
	if options.Scope == InlineCachePersonal {
		fields["private"] = true
	}
	if options.NextOffset != "" {
		fields["next_offset"] = options.NextOffset
	}
	return x.queryAnswer(ctx, "messages.setInlineBotResults", fields)
}

package runtime

import (
	"context"
	"time"
	"unicode/utf8"

	"github.com/i-execute/GTG/botapi"
)

type InlineCacheScope uint8

const (
	InlineCachePersonal InlineCacheScope = iota
	InlineCacheShared
)

type InlinePageOptions struct {
	CacheTime  time.Duration
	Scope      InlineCacheScope
	NextOffset string
}

func (p InlinePageOptions) valid(results []InlineResult) bool {
	return (p.Scope == InlineCachePersonal || p.Scope == InlineCacheShared) && len(p.NextOffset) <= 64 && utf8.ValidString(p.NextOffset) && validInlineAnswer(results, p.CacheTime)
}

// AnswerInlinePage answers an article query with an optional pagination cursor.
// The zero-value scope asks Telegram to keep the result cache per querying user.
// Custom native transports must implement page delivery, never silently share.
func (x *Client) AnswerInlinePage(ctx context.Context, id Bytes, results []InlineResult, options InlinePageOptions) (botapi.Result, error) {
	return x.answerInline(ctx, id, results, options, true)
}

package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/i-execute/GTG-MTProto-template/internal/cache"
	"github.com/i-execute/GTG-MTProto-template/internal/observability"
	"github.com/i-execute/GTG-MTProto-template/internal/supervisor"
)

type Middleware func(next supervisor.EnvelopeHandler) supervisor.EnvelopeHandler

func Chain(h supervisor.EnvelopeHandler, mws ...Middleware) supervisor.EnvelopeHandler {
	for i := len(mws) - 1; i >= 0; i-- {
		if mws[i] != nil {
			h = mws[i](h)
		}
	}
	return h
}

func Recover(log *slog.Logger, metrics *observability.Metrics) Middleware {
	return func(next supervisor.EnvelopeHandler) supervisor.EnvelopeHandler {
		return func(ctx context.Context, env *supervisor.Envelope) (err error) {
			defer func() {
				if rec := recover(); rec != nil {
					if metrics != nil {
						metrics.ErrorsTotal.WithLabelValues(env.AccountID, "panic").Inc()
					}
					if log != nil {
						log.Error("userbot handler panic", "account_id", env.AccountID, "panic", rec)
					}
					err = fmt.Errorf("panic: %v", rec)
				}
			}()
			return next(ctx, env)
		}
	}
}

func Observe(log *slog.Logger, metrics *observability.Metrics) Middleware {
	return func(next supervisor.EnvelopeHandler) supervisor.EnvelopeHandler {
		return func(ctx context.Context, env *supervisor.Envelope) error {
			if metrics != nil {
				metrics.UpdatesTotal.WithLabelValues(env.AccountID, string(env.Kind)).Inc()
			}
			err := next(ctx, env)
			if err != nil && metrics != nil {
				metrics.ErrorsTotal.WithLabelValues(env.AccountID, string(env.Kind)).Inc()
			}
			return err
		}
	}
}

// Throttle enforces per-(account_id, user_id) rate limits with stack-formatted keys.
func Throttle(store cache.Store, burst int, window time.Duration, metrics *observability.Metrics) Middleware {
	if burst <= 0 {
		burst = 4
	}
	if window <= 0 {
		window = 1500 * time.Millisecond
	}
	return func(next supervisor.EnvelopeHandler) supervisor.EnvelopeHandler {
		return func(ctx context.Context, env *supervisor.Envelope) error {
			if store == nil || env.UserID == 0 || env.Kind == supervisor.KindChatMember {
				return next(ctx, env)
			}
			if env.Client != nil && env.Client.IsOwner(env.UserID) {
				return next(ctx, env)
			}
			var keyBuf [64]byte
			b := append(keyBuf[:0], env.AccountID...)
			b = append(b, ':')
			b = append(b, env.Kind...)
			b = append(b, ':')
			b = strconv.AppendInt(b, env.UserID, 10)

			allowed, _, _, err := cache.AllowRateBytes(ctx, store, b, burst, window)
			if err == nil && !allowed {
				if metrics != nil {
					metrics.ThrottledTotal.WithLabelValues(env.AccountID, string(env.Kind)).Inc()
				}
				return nil
			}
			return next(ctx, env)
		}
	}
}

const lockStripes = 4096

// PerAccountChatSerializer uses a fixed 4096-stripe mutex table keyed by inline
// FNV-1a(accountID, chatID): zero allocations, O(1) bounded memory forever.
type PerAccountChatSerializer struct {
	stripes [lockStripes]sync.Mutex
}

func NewPerAccountChatSerializer() *PerAccountChatSerializer {
	return &PerAccountChatSerializer{}
}

func (s *PerAccountChatSerializer) Middleware() Middleware {
	return func(next supervisor.EnvelopeHandler) supervisor.EnvelopeHandler {
		return func(ctx context.Context, env *supervisor.Envelope) error {
			if env.ChatID == 0 {
				return next(ctx, env)
			}
			var h uint64 = 14695981039346656037
			for i := 0; i < len(env.AccountID); i++ {
				h ^= uint64(env.AccountID[i])
				h *= 1099511628211
			}
			h ^= uint64(env.ChatID) * 0x9e3779b97f4a7c15
			mu := &s.stripes[(h^(h>>16))&(lockStripes-1)]
			mu.Lock()
			defer mu.Unlock()
			return next(ctx, env)
		}
	}
}

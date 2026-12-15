package middleware_test

import (
	"context"
	"testing"
	"time"

	"github.com/i-execute/GTG-MTProto-template/internal/cache"
	"github.com/i-execute/GTG-MTProto-template/internal/middleware"
	"github.com/i-execute/GTG-MTProto-template/internal/supervisor"
)

func BenchmarkUserbotHotPathThrottleAndStripedLock(b *testing.B) {
	store := cache.NewMemory(65536)
	ser := middleware.NewPerAccountChatSerializer()
	h := middleware.Chain(
		func(context.Context, *supervisor.Envelope) error { return nil },
		middleware.Throttle(store, 1_000_000, time.Second, nil),
		ser.Middleware(),
	)
	ctx := context.Background()
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		env := &supervisor.Envelope{AccountID: "acc-1", Kind: supervisor.KindMessage, UserID: 42, ChatID: 100}
		var i int64
		for pb.Next() {
			i++
			env.UserID = (i & 1023) + 1
			env.ChatID = (i & 1023) + 1
			_ = h(ctx, env)
		}
	})
}

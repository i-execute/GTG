package updates

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/tl"
)

type pinnedChannelGapCaller struct {
	active     *tl.Schema
	want, sent any
	count      int
}

func (c *pinnedChannelGapCaller) Call(context.Context, tl.Dynamic) (tl.Dynamic, error) {
	return tl.Dynamic{}, errors.New("unbound channel fetch")
}
func (c *pinnedChannelGapCaller) BindSchema() (*tl.Schema, func(context.Context, tl.Dynamic) (tl.Dynamic, error)) {
	return c.active, func(_ context.Context, q tl.Dynamic) (tl.Dynamic, error) {
		c.count++
		peer := q.Fields["channel"].(tl.Dynamic)
		c.sent = peer.Fields["channel_id"]
		if peer.Fields["access_hash"] != int64(0x7ffffffff) || c.sent != c.want || q.Fields["pts"] != int32(5) {
			return tl.Dynamic{}, errors.New("incorrect inputChannel")
		}
		return tl.Dynamic{Name: "updates.channelDifferenceEmpty", Fields: map[string]any{"final": true, "pts": int32(6)}}, nil
	}
}
func TestHistoricalChannelGapRequestUsesTheBoundLayerAndExactPeer(t *testing.T) {
	cache := entities.New()
	for _, id := range []int64{22, math.MaxInt32 + 1} {
		if e := cache.Put(entities.Entity{Kind: entities.Channel, ID: id, AccessHash: 0x7ffffffff}); e != nil {
			t.Fatal(e)
		}
	}
	for _, typ := range []string{"int", "long"} {
		s, e := tl.Build([]tl.Declaration{{Name: "inputChannel", Constructor: 12, Result: "InputChannel", Fields: []tl.Field{{Name: "channel_id", Type: typ, Flag: -1}, {Name: "access_hash", Type: "long", Flag: -1}}}})
		if e != nil {
			t.Fatal(e)
		}
		c := &pinnedChannelGapCaller{active: s}
		f := telegramChannelFetcher(c, cache)
		for _, id := range []int64{22, math.MaxInt32 + 1} {
			before := c.count
			c.want = id
			if typ == "int" {
				c.want = int32(id)
			}
			page, e := f(t.Context(), id, 5)
			if typ == "int" && id > math.MaxInt32 {
				if !errors.Is(e, ErrTelegramDifference) || c.count != before {
					t.Fatalf("overflow sent: %v count=%d", e, c.count)
				}
				continue
			}
			if e != nil || c.count != before+1 || !page.final || page.pts != 6 || !page.origin.supplied || page.origin.schema != s {
				t.Fatalf("%s id=%d page=%+v err=%v count=%d", typ, id, page, e, c.count)
			}
		}
	}
}

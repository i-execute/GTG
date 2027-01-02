package updates

import (
	"context"
	"math"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/tl"
)

type channelPage struct {
	origin  schemaOrigin
	pts     int
	updates []tl.Dynamic
	final   bool
}
type channelFetcher func(context.Context, int64, int) (channelPage, error)

func messageDestination(v tl.Dynamic) (tl.Dynamic, bool) {
	raw, present := v.Fields["peer_id"]
	if !present {
		raw = v.Fields["to_id"]
	}
	peer, ok := raw.(tl.Dynamic)
	return peer, ok
}

func channelID(v tl.Dynamic) (int64, bool) {
	if n, ok := v.Fields["channel_id"].(int64); ok && n > 0 {
		return n, true
	}
	if n, ok := v.Fields["channel_id"].(int32); ok && n > 0 {
		return int64(n), true
	}
	if msg, ok := v.Fields["message"].(tl.Dynamic); ok {
		if peer, ok := messageDestination(msg); ok && peer.Name == "peerChannel" {
			return channelID(peer)
		}
	}
	if peer, ok := v.Fields["peer"].(tl.Dynamic); ok && peer.Name == "peerChannel" {
		return channelID(peer)
	}
	return 0, false
}

func (x *Engine) applyChannel(ctx context.Context, v tl.Dynamic, id int64) error {
	if v.Name == "updateChannelTooLong" {
		seed, _ := dynamicInt(v.Fields["pts"])
		return x.recoverChannel(ctx, id, seed)
	}
	pts, ok := dynamicInt(v.Fields["pts"])
	if !ok || pts < 0 {
		return ErrState
	}
	count := 0
	if raw, exists := v.Fields["pts_count"]; exists {
		var ok bool
		count, ok = dynamicInt(raw)
		if !ok {
			return ErrState
		}
	}
	if count < 0 || count > pts {
		return ErrState
	}
	for tries := 0; ; tries++ {
		local, known := x.state.ChannelPTS(id)
		if !known {
			if pts < 1 || !validCounter(pts) {
				return ErrState
			}
			held, err := x.state.reserveChannel(id)
			if err != nil {
				return err
			}
			if held {
				defer x.state.releaseChannel(id)
			}
			if err := x.dispatch(ctx, v); err != nil {
				return err
			}
			first := pts
			if count == 0 && first > 1 {
				first--
			}
			return x.state.SetChannelPTS(id, first)
		}
		skip, e := orderCounter(local, pts, count)
		if e != nil {
			if tries > 0 {
				return e
			}
			if err := x.recoverChannel(ctx, id, 0); err != nil {
				return err
			}
			continue
		}
		if skip {
			return nil
		}
		if err := x.dispatch(ctx, v); err != nil {
			return err
		}
		return x.state.SetChannelPTS(id, pts)
	}
}

func (x *Engine) recoverChannel(ctx context.Context, id int64, seed int) error {
	if x.channelFetch == nil {
		return ErrDifference
	}
	for attempt := 0; attempt < x.maxRecovery; attempt++ {
		if e := ctx.Err(); e != nil {
			return e
		}
		local, known := x.state.ChannelPTS(id)
		if !known {
			if seed < 1 {
				return ErrDifference
			}
			held, err := x.state.reserveChannel(id)
			if err != nil {
				return err
			}
			if held {
				defer x.state.releaseChannel(id)
			}
			local = seed
		}
		page, e := x.channelFetch(ctx, id, local)
		if e != nil {
			return e
		}
		if !validCounter(page.pts) || page.pts < local || (!page.final && page.pts == local) {
			return ErrDifference
		}
		pageCtx := page.origin.context(ctx)
		for _, v := range page.updates {
			if e := ctx.Err(); e != nil {
				return e
			}
			if x.observe != nil {
				if e := x.observe(pageCtx, v); e != nil {
					return e
				}
			}
			if e := x.dispatch(pageCtx, v); e != nil {
				return e
			}
		}
		if e := x.state.SetChannelPTS(id, page.pts); e != nil {
			return e
		}
		if page.final {
			return nil
		}
	}
	return ErrDifference
}

func telegramChannelFetcher(c Caller, cache *entities.Cache) channelFetcher {
	if cache == nil || c == nil {
		return nil
	}
	return func(ctx context.Context, id int64, pts int) (channelPage, error) {
		if id <= 0 || pts < 1 || pts > math.MaxInt32 {
			return channelPage{}, ErrTelegramDifference
		}
		peer, ok := cache.ChannelByID(id)
		if !ok {
			return channelPage{}, entities.ErrEntity
		}
		value, origin, e := fetchChannelDifference(ctx, c, peer, id, int32(pts))
		if e != nil {
			return channelPage{}, e
		}
		if e = cache.Ingest(value); e != nil {
			return channelPage{}, e
		}
		final, _ := value.Fields["final"].(bool)
		page := channelPage{origin: origin, final: final}
		switch value.Name {
		case "updates.channelDifferenceEmpty", "updates.channelDifference":
			n, ok := telegramInt(value.Fields["pts"])
			if !ok {
				return channelPage{}, ErrTelegramDifference
			}
			page.pts = n
			page.updates = channelMessages(value.Fields["new_messages"])
			page.updates = append(page.updates, updatesField(value.Fields["other_updates"])...)
		case "updates.channelDifferenceTooLong":
			dialog, ok := value.Fields["dialog"].(tl.Dynamic)
			if !ok {
				return channelPage{}, ErrTelegramDifference
			}
			return channelPage{}, historyGap(id, pts, dialog.Fields["pts"])
		default:
			return channelPage{}, ErrTelegramDifference
		}
		return page, nil
	}
}

func fetchChannelDifference(ctx context.Context, c Caller, peer tl.Dynamic, id int64, pts int32) (tl.Dynamic, schemaOrigin, error) {
	request := tl.Dynamic{Name: "updates.getChannelDifference", Fields: map[string]any{"channel": peer, "filter": tl.Dynamic{Name: "channelMessagesFilterEmpty"}, "pts": pts, "limit": int32(100)}}
	b, ok := c.(interface {
		BindSchema() (*tl.Schema, func(context.Context, tl.Dynamic) (tl.Dynamic, error))
	})
	if !ok {
		return fetchWithOrigin(ctx, c, request)
	}
	s, send := b.BindSchema()
	if s == nil || send == nil {
		return tl.Dynamic{}, schemaOrigin{}, ErrTelegramDifference
	}
	if d, ok := s.Declaration(peer.Name); ok {
		for _, f := range d.Fields {
			if f.Name == "channel_id" && f.Type == "int" {
				if id < 1 || id > math.MaxInt32 {
					return tl.Dynamic{}, schemaOrigin{}, ErrTelegramDifference
				}
				peer.Fields["channel_id"] = int32(id)
				break
			}
		}
	}
	v, e := send(ctx, request)
	return v, schemaOrigin{s, true}, e
}

func channelMessages(raw any) []tl.Dynamic {
	messages := updatesField(raw)
	out := make([]tl.Dynamic, 0, len(messages))
	for _, m := range messages {
		out = append(out, tl.Dynamic{Name: "updateNewChannelMessage", Fields: map[string]any{"message": m}})
	}
	return out
}

package updates

import (
	"context"
	"errors"
	"math"
	"sync"

	"github.com/i-execute/GTG/tl"
)

var ErrDifference = errors.New("gtg: update difference recovery failed")

type Difference struct {
	Updates []tl.Dynamic
	State   Snapshot
	Final   bool
}

type Fetcher func(context.Context, Snapshot) (Difference, error)
type Handler func(context.Context, tl.Dynamic) error

type Engine struct {
	mu           sync.Mutex
	state        *State
	fetch        decodedFetcher
	initial      func(context.Context) (Snapshot, error)
	channelFetch channelFetcher
	observe      Handler
	handle       Handler
	maxRecovery  int
}

func NewEngine(state *State, fetch Fetcher, handle Handler) (*Engine, error) {
	if state == nil {
		return nil, ErrState
	}
	e := &Engine{state: state, handle: handle, maxRecovery: 16}
	if fetch != nil {
		e.fetch = func(ctx context.Context, from Snapshot) (Difference, schemaOrigin, error) {
			d, err := fetch(ctx, from)
			return d, schemaOrigin{}, err
		}
	}
	return e, nil
}

func (x *Engine) State() *State {
	if x == nil {
		return nil
	}
	return x.state
}

func (x *Engine) Apply(ctx context.Context, value tl.Dynamic) error {
	return x.ApplyBatch(ctx, []tl.Dynamic{value})
}

func (x *Engine) ApplyBatch(ctx context.Context, values []tl.Dynamic) error {
	if x == nil || x.state == nil || ctx == nil {
		return ErrState
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	for _, value := range values {
		if err := x.apply(ctx, value); err != nil {
			return err
		}
	}
	return nil
}

func (x *Engine) CatchUp(ctx context.Context) error {
	if x == nil || x.state == nil || ctx == nil {
		return ErrState
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if x.state.Snapshot() == (Snapshot{}) && x.initial != nil {
		checkpoint, err := x.initial(ctx)
		if err != nil {
			return err
		}
		return x.state.Replace(checkpoint)
	}
	return x.recover(ctx)
}

func (x *Engine) Recover(ctx context.Context) error {
	if x == nil || x.state == nil || ctx == nil {
		return ErrState
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.recover(ctx)
}

func (x *Engine) apply(ctx context.Context, value tl.Dynamic) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if x.observe != nil {
		if err := x.observe(ctx, value); err != nil {
			return err
		}
	}
	switch value.Name {
	case "updates", "updatesCombined":
		return x.applyEnvelope(ctx, value)
	case "updateShort":
		date, ok := dynamicInt(value.Fields["date"])
		if !ok {
			return ErrState
		}
		update, ok := value.Fields["update"].(tl.Dynamic)
		if !ok || date < 0 {
			return ErrState
		}
		if err := x.applySingle(ctx, update); err != nil {
			return err
		}
		return x.state.ApplySeqRange(0, 0, date)
	case "updatesTooLong":
		return x.recover(ctx)
	default:
		return x.applySingle(ctx, value)
	}
}

func (x *Engine) applyEnvelope(ctx context.Context, value tl.Dynamic) error {
	date, ok := dynamicInt(value.Fields["date"])
	if !ok {
		return ErrState
	}
	sequence, sequenceOK := dynamicInt(value.Fields["seq"])
	if !sequenceOK {
		return ErrState
	}
	start := sequence
	if value.Name == "updatesCombined" {
		var startOK bool
		start, startOK = dynamicInt(value.Fields["seq_start"])
		if !startOK {
			return ErrState
		}
	}
	if date < 0 || start < 0 || sequence < start || (start == 0 && sequence != 0) {
		return ErrState
	}
	items, ok := dynamicUpdates(value.Fields["updates"])
	if !ok {
		return ErrState
	}
	for _, item := range items {
		if hasBoxCounter(item) {
			if err := x.applySingle(ctx, item); err != nil {
				return err
			}
		}
	}
	for tries := 0; ; tries++ {
		local := x.state.Snapshot().Seq
		if start == 0 || local == start-1 {
			break
		}
		if local >= start {
			return nil
		}
		if tries > 0 {
			return &Gap{Have: local, WantFrom: local + 1, WantTo: sequence}
		}
		if err := x.recover(ctx); err != nil {
			return err
		}
	}
	for _, item := range items {
		if !hasBoxCounter(item) {
			if err := x.applySingle(ctx, item); err != nil {
				return err
			}
		}
	}
	return x.state.ApplySeqRange(start, sequence, date)
}

func hasBoxCounter(v tl.Dynamic) bool {
	if v.Name == "updateChannelTooLong" {
		return true
	}
	_, pts := v.Fields["pts"]
	_, qts := v.Fields["qts"]
	return pts || qts
}

func orderCounter(local, remote, count int) (bool, error) {
	if remote < 0 || count < 0 || count > remote {
		return false, ErrState
	}
	first := remote - count
	if local < first {
		return false, &Gap{Have: local, WantFrom: local + 1, WantTo: remote}
	}
	return local > first, nil
}

func plannedCounters(from Snapshot, value tl.Dynamic) (Snapshot, bool, error) {
	next := from
	switch value.Name {
	case "updateShortMessage", "updateShortChatMessage", "updateShortSentMessage":
		date, ok := dynamicInt(value.Fields["date"])
		if !ok || date < 0 {
			return from, false, ErrState
		}
		if date > next.Date {
			next.Date = date
		}
	}
	if field, exists := value.Fields["pts"]; exists {
		pts, ok := dynamicInt(field)
		if !ok {
			return from, false, ErrState
		}
		count := 0
		if v, exists := value.Fields["pts_count"]; exists {
			var ok bool
			count, ok = dynamicInt(v)
			if !ok {
				return from, false, ErrState
			}
		}
		skip, err := orderCounter(from.PTS, pts, count)
		if skip || err != nil {
			return from, skip, err
		}
		next.PTS = pts
	}
	if field, exists := value.Fields["qts"]; exists {
		qts, ok := dynamicInt(field)
		if !ok {
			return from, false, ErrState
		}
		skip, err := orderCounter(from.QTS, qts, 1)
		if skip || err != nil {
			return from, skip, err
		}
		next.QTS = qts
	}
	return next, false, nil
}

func (x *Engine) applySingle(ctx context.Context, value tl.Dynamic) error {
	if _, has := value.Fields["pts"]; has || value.Name == "updateChannelTooLong" {
		if id, ok := channelID(value); ok {
			return x.applyChannel(ctx, value, id)
		}
	}
	for tries := 0; ; tries++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		from := x.state.Snapshot()
		next, skip, err := plannedCounters(from, value)
		if err != nil {
			var gap *Gap
			if tries > 0 || !errors.As(err, &gap) {
				return err
			}
			if err = x.recover(ctx); err != nil {
				return err
			}
			continue
		}
		if skip {
			return nil
		}
		if err := x.dispatch(ctx, value); err != nil {
			return err
		}
		if next == from {
			return nil
		}
		return x.state.Replace(next)
	}
}

func (x *Engine) recover(ctx context.Context) error {
	if x.fetch == nil {
		return ErrDifference
	}
	for attempt := 0; attempt < x.maxRecovery; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		from := x.state.Snapshot()
		page, origin, err := x.fetch(ctx, from)
		if err != nil {
			return err
		}
		end := page.State
		if !valid(end) || end.PTS < from.PTS || end.QTS < from.QTS || end.Date < from.Date || end.Seq < from.Seq || (!page.Final && end == from) {
			return ErrDifference
		}
		pageCtx := origin.context(ctx)
		for _, value := range page.Updates {
			if err := ctx.Err(); err != nil {
				return err
			}
			if x.observe != nil {
				if err := x.observe(pageCtx, value); err != nil {
					return err
				}
			}
			if _, counted := value.Fields["pts"]; counted || value.Name == "updateChannelTooLong" {
				if id, ok := channelID(value); ok {
					if err := x.applyChannel(pageCtx, value, id); err != nil {
						return err
					}
					continue
				}
				if value.Name == "updateChannelTooLong" {
					return ErrState
				}
			}
			if err := x.dispatch(pageCtx, value); err != nil {
				return err
			}
		}
		if err := x.state.Replace(end); err != nil {
			return err
		}
		if page.Final {
			return nil
		}
	}
	return ErrDifference
}

func (x *Engine) dispatch(ctx context.Context, value tl.Dynamic) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if x.handle != nil {
		return x.handle(ctx, value)
	}
	return nil
}

func dynamicUpdates(value any) ([]tl.Dynamic, bool) {
	if v, ok := value.([]tl.Dynamic); ok {
		return v, true
	}
	raw, ok := value.([]any)
	if !ok {
		return nil, false
	}
	result := make([]tl.Dynamic, 0, len(raw))
	for _, item := range raw {
		update, ok := item.(tl.Dynamic)
		if !ok {
			return nil, false
		}
		result = append(result, update)
	}
	return result, true
}

func dynamicInt(value any) (int, bool) {
	switch n := value.(type) {
	case int:
		if validCounter(n) {
			return n, true
		}
	case int32:
		if n >= 0 {
			return int(n), true
		}
	case int64:
		if n >= 0 && n <= math.MaxInt32 {
			return int(n), true
		}
	case uint32:
		if n <= math.MaxInt32 {
			return int(n), true
		}
	}
	return 0, false
}

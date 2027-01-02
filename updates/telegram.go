package updates

import (
	"context"
	"errors"
	"github.com/i-execute/GTG/internal/mask"
	"math"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/tl"
)

var ErrTelegramDifference = errors.New("gtg: invalid telegram difference")

type Caller interface {
	Call(context.Context, tl.Dynamic) (tl.Dynamic, error)
}

func NewTelegramFetcher(caller Caller, cache *entities.Cache) Fetcher {
	f := telegramFetcher(caller, cache)
	if f == nil {
		return nil
	}
	return func(ctx context.Context, from Snapshot) (Difference, error) { d, _, e := f(ctx, from); return d, e }
}

func telegramFetcher(caller Caller, cache *entities.Cache) decodedFetcher {
	if caller == nil {
		return nil
	}
	return func(ctx context.Context, from Snapshot) (Difference, schemaOrigin, error) {
		if !valid(from) {
			return Difference{}, schemaOrigin{}, ErrTelegramDifference
		}
		request := tl.Dynamic{
			Name: mask.UpdatesGetDifference.String(),
			Fields: map[string]any{
				"flags": int32(0),
				"pts":   int32(from.PTS),
				"date":  int32(from.Date),
				"qts":   int32(from.QTS),
			},
		}
		value, origin, err := fetchWithOrigin(ctx, caller, request)
		if err != nil {
			return Difference{}, schemaOrigin{}, err
		}
		if cache != nil {
			if err := cache.Ingest(value); err != nil {
				return Difference{}, schemaOrigin{}, err
			}
		}
		d, e := telegramDifference(value, from)
		return d, origin, e
	}
}

func NewTelegramEngine(state *State, caller Caller, cache *entities.Cache, handle Handler) (*Engine, error) {
	if caller == nil {
		return nil, ErrTelegramDifference
	}
	engine, err := NewEngine(state, nil, handle)
	if err != nil {
		return engine, err
	}
	engine.fetch = telegramFetcher(caller, cache)
	engine.initial = func(ctx context.Context) (Snapshot, error) { d, e := telegramState(ctx, caller); return d.State, e }
	if cache == nil {
		return engine, nil
	}
	engine.channelFetch = telegramChannelFetcher(caller, cache)
	engine.observe = func(ctx context.Context, value tl.Dynamic) error {
		return cache.Ingest(value)
	}
	return engine, nil
}

func telegramDifference(value tl.Dynamic, from Snapshot) (Difference, error) {
	switch value.Name {
	case mask.UpdatesDifference.String():
		state, ok := snapshot(value.Fields["state"])
		if !ok {
			return Difference{}, ErrTelegramDifference
		}
		return Difference{Updates: differenceUpdates(value), State: state, Final: true}, nil
	case mask.UpdatesDifferenceSlice.String():
		state, ok := snapshot(value.Fields["intermediate_state"])
		if !ok {
			return Difference{}, ErrTelegramDifference
		}
		return Difference{Updates: differenceUpdates(value), State: state, Final: false}, nil
	case mask.UpdatesDifferenceEmpty.String():
		state := from
		date, dateOK := telegramInt(value.Fields["date"])
		sequence, sequenceOK := telegramInt(value.Fields["seq"])
		if !dateOK || !sequenceOK || date < from.Date || sequence < from.Seq {
			return Difference{}, ErrTelegramDifference
		}
		state.Date = date
		state.Seq = sequence
		return Difference{State: state, Final: true}, nil
	case mask.UpdatesDifferenceTooLong.String():
		return Difference{}, historyGap(0, from.PTS, value.Fields["pts"])
	default:
		return Difference{}, ErrTelegramDifference
	}
}

func telegramState(ctx context.Context, caller Caller) (Difference, error) {
	value, err := caller.Call(ctx, tl.Dynamic{Name: mask.UpdatesGetState.String(), Fields: map[string]any{}})
	if err != nil {
		return Difference{}, err
	}
	state, ok := snapshot(value)
	if !ok {
		return Difference{}, ErrTelegramDifference
	}
	return Difference{State: state, Final: true}, nil
}

func differenceUpdates(value tl.Dynamic) []tl.Dynamic {
	var updates []tl.Dynamic
	for _, message := range updatesField(value.Fields["new_messages"]) {
		name := "updateNewMessage"
		if peer, ok := messageDestination(message); ok && peer.Name == "peerChannel" {
			name = "updateNewChannelMessage"
		}
		updates = append(updates, tl.Dynamic{Name: name, Fields: map[string]any{"message": message}})
	}
	for _, message := range updatesField(value.Fields["new_encrypted_messages"]) {
		updates = append(updates, tl.Dynamic{Name: "updateNewEncryptedMessage", Fields: map[string]any{"message": message}})
	}
	return append(updates, updatesField(value.Fields["other_updates"])...)
}

func updatesField(value any) []tl.Dynamic {
	if v, ok := value.([]tl.Dynamic); ok {
		return v
	}
	raw, ok := value.([]any)
	if !ok {
		return nil
	}
	result := make([]tl.Dynamic, 0, len(raw))
	for _, item := range raw {
		if update, ok := item.(tl.Dynamic); ok {
			result = append(result, update)
		}
	}
	return result
}

func snapshot(value any) (Snapshot, bool) {
	dynamic, ok := value.(tl.Dynamic)
	if !ok || dynamic.Name != mask.UpdatesState.String() {
		return Snapshot{}, false
	}
	pts, ptsOK := telegramInt(dynamic.Fields["pts"])
	qts, qtsOK := telegramInt(dynamic.Fields["qts"])
	date, dateOK := telegramInt(dynamic.Fields["date"])
	sequence, sequenceOK := telegramInt(dynamic.Fields["seq"])
	if !ptsOK || !qtsOK || !dateOK || !sequenceOK || pts < 0 || qts < 0 || date < 0 || sequence < 0 {
		return Snapshot{}, false
	}
	return Snapshot{PTS: pts, QTS: qts, Date: date, Seq: sequence}, true
}

func telegramInt(value any) (int, bool) {
	switch value := value.(type) {
	case int:
		return value, validCounter(value)
	case int32:
		return int(value), value >= 0
	case int64:
		if value < 0 || value > math.MaxInt32 {
			return 0, false
		}
		return int(value), true
	}
	return 0, false
}

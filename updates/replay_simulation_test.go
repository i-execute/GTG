package updates

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"testing"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/vault"
)

type journalEvent struct{ channel, pts, date int }
type replayOracle struct {
	t                          *testing.T
	log                        []journalEvent
	heads                      [9]int
	clock                      int
	accountCalls, channelCalls int
}

func (s *replayOracle) item(e journalEvent) tl.Dynamic {
	if e.channel != 0 {
		return channelEvent(int64(e.channel), int32(e.pts), 1)
	}
	return tl.Dynamic{Name: "updateDeleteMessages", Fields: map[string]any{"messages": []any{int32(e.pts)}, "pts": int32(e.pts), "pts_count": int32(1)}}
}

func (s *replayOracle) Call(_ context.Context, request tl.Dynamic) (tl.Dynamic, error) {
	s.t.Helper()
	r := historyWire(s.t, request)
	pts := int(r.Fields["pts"].(int32))
	var items []any
	switch r.Name {
	case "updates.getDifference":
		s.accountCalls++
		dt := int(r.Fields["date"].(int32))
		end := pts
		date := dt
		final := true
		for _, e := range s.log {
			if (e.channel == 0 && e.pts <= pts) || (e.channel != 0 && e.date <= dt) {
				continue
			}
			if len(items) == 14 {
				final = false
				break
			}
			items = append(items, s.item(e))
			date = max(date, e.date)
			if e.channel == 0 {
				end = e.pts
			}
		}
		if final {
			date = max(date, s.clock)
		}
		st := historyValue(s.t, "updates.state", map[string]any{"pts": int32(end), "date": int32(date), "qts": int32(0), "seq": int32(0)})
		name, field := "updates.differenceSlice", "intermediate_state"
		if final {
			name, field = "updates.difference", "state"
		}
		return historyWire(s.t, historyValue(s.t, name, map[string]any{"other_updates": items, field: st})), nil
	case "updates.getChannelDifference":
		s.channelCalls++
		ch := int(r.Fields["channel"].(tl.Dynamic).Fields["channel_id"].(int64))
		end := pts
		final := true
		for _, e := range s.log {
			if e.channel != ch || e.pts <= pts {
				continue
			}
			if len(items) == 6 {
				final = false
				break
			}
			items = append(items, s.item(e))
			end = e.pts
		}
		return historyWire(s.t, historyValue(s.t, "updates.channelDifference", map[string]any{"final": final, "pts": int32(end), "other_updates": items})), nil
	}
	return tl.Dynamic{}, fmt.Errorf("unexpected RPC: %s", r.Name)
}

func TestMixedReplayAcrossRestarts(t *testing.T) {
	seed := int64(2359)
	if v := os.Getenv("GTG_UPDATE_REPLAY_SEED"); v != "" {
		n, e := strconv.ParseInt(v, 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		seed = n
	}
	rng := rand.New(rand.NewSource(seed))
	st, e := New(Snapshot{PTS: 100, Date: 100})
	if e != nil {
		t.Fatal(e)
	}
	cache := entities.New()
	journal := &replayOracle{t: t, clock: 100}
	var receipts [9]int
	for ch := range receipts {
		receipts[ch] = 100
		journal.heads[ch] = 100
		if ch > 0 {
			if e := st.SetChannelPTS(int64(ch), 100); e != nil {
				t.Fatal(e)
			}
			if e := cache.Put(entities.Entity{Kind: entities.Channel, ID: int64(ch), AccessHash: int64(900 + ch)}); e != nil {
				t.Fatal(e)
			}
		}
	}
	count, restarts, duplicates := 0, 0, 0
	handler := func(_ context.Context, v tl.Dynamic) error {
		pts, ok := dynamicInt(v.Fields["pts"])
		if !ok {
			return fmt.Errorf("no PTS: %+v", v)
		}
		id, _ := channelID(v)
		if pts != receipts[id]+1 {
			return fmt.Errorf("channel=%d was %d next=%d", id, receipts[id], pts)
		}
		receipts[id] = pts
		count++
		return nil
	}
	engine, e := NewTelegramEngine(st, journal, cache, handler)
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	v := vault.New()
	defer v.Destroy()
	for n := 0; n < 1024; n++ {
		ch := rng.Intn(len(receipts))
		journal.clock++
		journal.heads[ch]++
		evt := journalEvent{ch, journal.heads[ch], journal.clock}
		journal.log = append(journal.log, evt)
		if rng.Intn(3) != 0 {
			w := historyWire(t, journal.item(evt))
			if e := engine.Apply(ctx, w); e != nil {
				t.Fatalf("seed=%d step=%d push: %v", seed, n, e)
			}
			if rng.Intn(3) == 0 {
				duplicates++
				if e := engine.Apply(ctx, w); e != nil {
					t.Fatal(e)
				}
			}
		}
		if rng.Intn(16) == 0 {
			if e := engine.CatchUp(ctx); e != nil {
				t.Fatalf("seed=%d step=%d catchup: %v", seed, n, e)
			}
		}
		if rng.Intn(39) == 0 {
			if e := st.Store(v, "fixture"); e != nil {
				t.Fatal(e)
			}
			st, e = Load(v, "fixture")
			if e != nil {
				t.Fatal(e)
			}
			engine, e = NewTelegramEngine(st, journal, cache, handler)
			if e != nil {
				t.Fatal(e)
			}
			restarts++
		}
	}
	if e := engine.CatchUp(ctx); e != nil {
		t.Fatal(e)
	}
	if receipts != journal.heads || count != len(journal.log) || journal.accountCalls == 0 || journal.channelCalls == 0 || restarts == 0 || duplicates == 0 || st.Snapshot().PTS != receipts[0] || st.Snapshot().Date != journal.clock {
		t.Fatalf("seed=%d got=%v want=%v count=%d state=%+v", seed, receipts, journal.heads, count, st.Snapshot())
	}
	for ch := 1; ch < len(receipts); ch++ {
		if n, ok := st.ChannelPTS(int64(ch)); !ok || n != receipts[ch] {
			t.Fatalf("channel %d got %d want %d", ch, n, receipts[ch])
		}
	}
	t.Logf("seed=%d receipts=%d duplicate_pushes=%d restarts=%d account_rpc=%d channel_rpc=%d", seed, count, duplicates, restarts, journal.accountCalls, journal.channelCalls)
}

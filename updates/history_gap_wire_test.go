package updates

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func historyValue(t *testing.T, name string, f map[string]any) tl.Dynamic {
	t.Helper()
	v, e := bootstrap.FakeDynamic(name, f)
	if e != nil {
		t.Fatal(e)
	}
	return v
}

func historyWire(t *testing.T, v tl.Dynamic) tl.Dynamic {
	t.Helper()
	s := schema.Builtin()
	data, e := s.Encode(v)
	if e != nil {
		t.Fatalf("encode %s: %v", v.Name, e)
	}
	result, u, e := s.Decode(data)
	if e != nil || u != nil {
		t.Fatalf("decode %s: %v %v", v.Name, e, u)
	}
	return result
}

type historyRPC struct {
	t         *testing.T
	responses []tl.Dynamic
	requests  []tl.Dynamic
}

func (c *historyRPC) Call(ctx context.Context, r tl.Dynamic) (tl.Dynamic, error) {
	c.t.Helper()
	c.requests = append(c.requests, historyWire(c.t, r))
	if len(c.responses) == 0 {
		c.t.Fatalf("unexpected %s", r.Name)
	}
	result := c.responses[0]
	c.responses = c.responses[1:]
	return historyWire(c.t, result), nil
}

func TestTruncatedHistoryWire(t *testing.T) {
	for _, ch := range []bool{false, true} {
		caseName := "account"
		if ch {
			caseName = "channel"
		}
		t.Run(caseName, func(t *testing.T) {
			s, _ := New(Snapshot{PTS: 10, Date: 6, Seq: 3})
			before := s.Snapshot()
			c := &historyRPC{t: t}
			cache := entities.New()
			if err := cache.Put(entities.Entity{Kind: entities.Channel, ID: 4, AccessHash: 26}); err != nil {
				t.Fatal(err)
			}
			if e := s.SetChannelPTS(4, 100); e != nil {
				t.Fatal(e)
			}
			var delivered int
			eng, _ := NewTelegramEngine(s, c, cache, func(context.Context, tl.Dynamic) error { delivered++; return nil })
			var err error
			if ch {
				peer := historyValue(t, "peerChannel", map[string]any{"channel_id": int64(4)})
				dialog := historyValue(t, "dialog", map[string]any{"flags": int32(1), "peer": peer, "pts": int32(109)})
				m := historyValue(t, "messageEmpty", map[string]any{"id": int32(7)})
				c.responses = []tl.Dynamic{historyValue(t, "updates.channelDifferenceTooLong", map[string]any{"flags": int32(1), "final": true, "dialog": dialog, "messages": []any{m}})}
				err = eng.Apply(context.Background(), historyWire(t, channelEvent(4, 110, 1)))
			} else {
				c.responses = []tl.Dynamic{historyValue(t, "updates.differenceTooLong", map[string]any{"pts": int32(39)})}
				err = eng.CatchUp(context.Background())
			}
			var gap *HistoryGap
			if !errors.As(err, &gap) || !errors.Is(err, ErrDifference) {
				t.Fatalf("not a history gap: %v", err)
			}
			want := HistoryGap{HavePTS: 10, ServerPTS: 39}
			if ch {
				want = HistoryGap{ChannelID: 4, HavePTS: 100, ServerPTS: 109}
			}
			if *gap != want || len(c.requests) != 1 || delivered != 0 || s.Snapshot() != before {
				t.Fatalf("gap=%+v calls=%d delivered=%d state=%+v", gap, len(c.requests), delivered, s.Snapshot())
			}
			if n, _ := s.ChannelPTS(4); n != 100 {
				t.Fatal(n)
			}
		})
	}
}

func TestMixedAccountChannelDifferenceWire(t *testing.T) {
	s, _ := New(Snapshot{PTS: 10, Date: 1})
	if e := s.SetChannelPTS(4, 104); e != nil {
		t.Fatal(e)
	}
	cache := entities.New()
	if e := cache.Put(entities.Entity{Kind: entities.Channel, ID: 4, AccessHash: 26}); e != nil {
		t.Fatal(e)
	}
	global := func(n int32) tl.Dynamic {
		return historyValue(t, "updateDeleteMessages", map[string]any{"messages": []any{n}, "pts": n, "pts_count": int32(1)})
	}
	state := func(n int32) tl.Dynamic {
		return historyValue(t, "updates.state", map[string]any{"pts": n, "date": int32(1), "qts": int32(0), "seq": int32(0)})
	}
	c := &historyRPC{t: t, responses: []tl.Dynamic{
		historyValue(t, "updates.differenceSlice", map[string]any{"other_updates": []any{global(11)}, "intermediate_state": state(11)}),
		historyValue(t, "updates.difference", map[string]any{"other_updates": []any{global(12), channelEvent(4, 105, 1)}, "state": state(12)}),
		historyValue(t, "updates.channelDifference", map[string]any{"flags": int32(1), "final": true, "pts": int32(106), "other_updates": []any{channelEvent(4, 106, 1)}}),
	}}
	var got []int
	eng, _ := NewTelegramEngine(s, c, cache, func(_ context.Context, v tl.Dynamic) error {
		n, _ := dynamicInt(v.Fields["pts"])
		got = append(got, n)
		return nil
	})
	if e := eng.CatchUp(context.Background()); e != nil {
		t.Fatal(e)
	}
	for _, v := range []tl.Dynamic{channelEvent(4, 105, 1), channelEvent(4, 107, 1), global(13)} {
		if e := eng.Apply(context.Background(), historyWire(t, v)); e != nil {
			t.Fatal(e)
		}
	}
	if want := []int{11, 12, 105, 106, 107, 13}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	if ch, _ := s.ChannelPTS(4); ch != 107 || s.Snapshot().PTS != 13 {
		t.Fatalf("account=%+v channel=%d", s.Snapshot(), ch)
	}
	if len(c.requests) != 3 {
		t.Fatalf("%v", c.requests)
	}
	for i, r := range c.requests {
		expected := []string{"updates.getDifference", "updates.getDifference", "updates.getChannelDifference"}[i]
		p := []int32{10, 11, 105}[i]
		if r.Name != expected || r.Fields["pts"] != p {
			t.Fatalf("RPC %d: %+v", i, r)
		}
	}
}

func TestShortWireDateCommitAndRetry(t *testing.T) {
	for _, name := range []string{"updateShortMessage", "updateShortChatMessage", "updateShortSentMessage"} {
		t.Run(name, func(t *testing.T) {
			s, _ := New(Snapshot{PTS: 3, Date: 10, Seq: 1})
			var attempts int
			fail := errors.New("handler not committed")
			engine, _ := NewEngine(s, nil, func(_ context.Context, v tl.Dynamic) error {
				attempts++
				if v.Name != name {
					t.Fatal(v.Name)
				}
				if attempts == 1 {
					return fail
				}
				return nil
			})
			u := historyWire(t, historyValue(t, name, map[string]any{"flags": int32(0), "id": int32(11), "pts": int32(4), "pts_count": int32(1), "date": int32(20)}))
			if err := engine.Apply(context.Background(), u); !errors.Is(err, fail) || s.Snapshot() != (Snapshot{PTS: 3, Date: 10, Seq: 1}) {
				t.Fatalf("failure: %v %+v", err, s.Snapshot())
			}
			if err := engine.Apply(context.Background(), u); err != nil || s.Snapshot() != (Snapshot{PTS: 4, Date: 20, Seq: 1}) {
				t.Fatalf("success: %v %+v", err, s.Snapshot())
			}
			u.Fields["date"] = int32(12)
			if err := engine.Apply(context.Background(), u); err != nil || attempts != 2 || s.Snapshot().Date != 20 {
				t.Fatalf("duplicate: %v %+v %d", err, s.Snapshot(), attempts)
			}
			u.Fields["pts"] = int32(5)
			u.Fields["date"] = int32(-2)
			if err := engine.Apply(context.Background(), u); !errors.Is(err, ErrState) || attempts != 2 || s.Snapshot().PTS != 4 {
				t.Fatalf("invalid: %v %+v %d", err, s.Snapshot(), attempts)
			}
		})
	}
}

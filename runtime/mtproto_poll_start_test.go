package runtime

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/updates"
)

type pollFixture struct {
	t        *testing.T
	requests []tl.Dynamic
	stateErr error
}

func (c *pollFixture) Call(_ context.Context, req tl.Dynamic) (tl.Dynamic, error) {
	req = retainedWire(c.t, req)
	c.requests = append(c.requests, req)
	switch req.Name {
	case "updates.getState":
		if c.stateErr != nil {
			return tl.Dynamic{}, c.stateErr
		}
		return retainedWire(c.t, retainedValue(c.t, "updates.state", map[string]any{"pts": int32(21), "qts": int32(2), "seq": int32(4), "date": int32(30)})), nil
	case "updates.getDifference":
		if req.Fields["pts"] != int32(21) || req.Fields["date"] != int32(30) || req.Fields["qts"] != int32(2) {
			return tl.Dynamic{}, errors.New("difference requested from wrong checkpoint")
		}
		msg := retainedValue(c.t, "message", map[string]any{"id": int32(6), "peer_id": retainedValue(c.t, "peerUser", map[string]any{"user_id": int64(9)}), "message": "next"})
		st := retainedValue(c.t, "updates.state", map[string]any{"pts": int32(22), "qts": int32(2), "seq": int32(4), "date": int32(31)})
		return retainedWire(c.t, retainedValue(c.t, "updates.difference", map[string]any{"new_messages": []any{msg}, "state": st})), nil
	}
	return tl.Dynamic{}, errors.New("unexpected request")
}

func TestPollingStartUsesLastKnownSnapshot(t *testing.T) {
	for _, tc := range []struct {
		name         string
		warm, failed bool
	}{{"first-start", false, false}, {"restart", true, false}, {"initial-failure", false, true}} {
		t.Run(tc.name, func(t *testing.T) {
			init := updates.Snapshot{}
			if tc.warm {
				init = updates.Snapshot{PTS: 21, QTS: 2, Seq: 4, Date: 30}
			}
			state, _ := updates.New(init)
			fixture := &pollFixture{t: t}
			fail := errors.New("getState failed")
			if tc.failed {
				fixture.stateErr = fail
			}
			a, e := NewMTProtoAdapter(fixture, state, entities.New(), 100*time.Millisecond)
			if e != nil {
				t.Fatal(e)
			}
			r := NewRouter()
			var seen []int64
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_, e = r.Handle(0, 0, func(_ context.Context, u Update) error { seen = append(seen, u.Message.ID); cancel(); return nil }, Type(KindMessage))
			if e != nil {
				t.Fatal(e)
			}
			bot, e := NewClient(WithTransport(TransportMTProto), WithMTProto(a), WithRouter(r))
			if e != nil {
				t.Fatal(e)
			}
			e = bot.Run(ctx)
			if tc.failed {
				if !errors.Is(e, fail) || state.Snapshot() != init || len(fixture.requests) != 1 || fixture.requests[0].Name != "updates.getState" || len(seen) != 0 {
					t.Fatalf("err=%v state=%+v requests=%v delivered=%v", e, state.Snapshot(), fixture.requests, seen)
				}
				return
			}
			want := []string{"updates.getState", "updates.getDifference"}
			if tc.warm {
				want = want[1:]
			}
			var got []string
			for _, r := range fixture.requests {
				got = append(got, r.Name)
			}
			if !errors.Is(e, context.Canceled) || !reflect.DeepEqual(got, want) || !reflect.DeepEqual(seen, []int64{6}) || state.Snapshot() != (updates.Snapshot{PTS: 22, QTS: 2, Seq: 4, Date: 31}) {
				t.Fatalf("err=%v requests=%v delivered=%v state=%+v", e, got, seen, state.Snapshot())
			}
		})
	}
}

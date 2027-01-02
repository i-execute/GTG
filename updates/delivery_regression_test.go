package updates

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func countedEvent(name string, pts, count int32) tl.Dynamic {
	return tl.Dynamic{Name: name, Fields: map[string]any{"pts": pts, "pts_count": count}}
}
func TestNumberedUpdatesCommitOnlyAfterHandlerAndIgnoreReplay(t *testing.T) {
	s, _ := New(Snapshot{PTS: 10, QTS: 3, Seq: 2, Date: 6})
	called := 0
	errRetry := errors.New("retry")
	eng, e := NewEngine(s, nil, func(_ context.Context, v tl.Dynamic) error {
		called++
		if called == 1 {
			return errRetry
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	ev := countedEvent("updateNewMessage", 11, 1)
	if e := eng.Apply(context.Background(), ev); !errors.Is(e, errRetry) {
		t.Fatal(e)
	}
	if s.Snapshot().PTS != 10 {
		t.Fatalf("unhandled event checkpointed: %+v", s.Snapshot())
	}
	for i := 0; i < 2; i++ {
		if e := eng.Apply(context.Background(), ev); e != nil {
			t.Fatal(e)
		}
	}
	if s.Snapshot().PTS != 11 || called != 2 {
		t.Fatalf("pts %d, attempts %d", s.Snapshot().PTS, called)
	}
	for i := 0; i < 2; i++ {
		if e := eng.Apply(context.Background(), tl.Dynamic{Name: "updateChatParticipant", Fields: map[string]any{"qts": int32(4)}}); e != nil {
			t.Fatal(e)
		}
	}
	if called != 3 || s.Snapshot().QTS != 4 {
		t.Fatalf("qts replay: %d / %d", called, s.Snapshot().QTS)
	}
}
func TestNumberedEnvelopeRetrySkipsDeliveredChildren(t *testing.T) {
	s, _ := New(Snapshot{PTS: 10, Seq: 2, Date: 6})
	var seen []string
	fail := true
	eng, _ := NewEngine(s, nil, func(_ context.Context, v tl.Dynamic) error {
		seen = append(seen, v.Name)
		if v.Name == "second" && fail {
			return errors.New("stop")
		}
		return nil
	})
	ev := tl.Dynamic{Name: "updates", Fields: map[string]any{"updates": []any{countedEvent("first", 11, 1), countedEvent("second", 12, 1)}, "date": int32(9), "seq": int32(3)}}
	if e := eng.Apply(context.Background(), ev); e == nil {
		t.Fatal("expected failure")
	}
	if x := s.Snapshot(); x.Seq != 2 || x.Date != 6 || x.PTS != 11 {
		t.Fatalf("partial checkpoint: %+v", x)
	}
	fail = false
	for i := 0; i < 2; i++ {
		if e := eng.Apply(context.Background(), ev); e != nil {
			t.Fatal(e)
		}
	}
	if !reflect.DeepEqual(seen, []string{"first", "second", "second"}) || s.Snapshot().Seq != 3 || s.Snapshot().Date != 9 {
		t.Fatalf("seen=%v state=%+v", seen, s.Snapshot())
	}
}
func TestGapAlreadyFilledByDifferenceDoesNotReplay(t *testing.T) {
	s, _ := New(Snapshot{PTS: 10})
	fetched := 0
	var seen []string
	eng, _ := NewEngine(s, func(_ context.Context, from Snapshot) (Difference, error) {
		fetched++
		return Difference{Updates: []tl.Dynamic{countedEvent("eleven", 11, 1), countedEvent("twelve", 12, 1)}, State: Snapshot{PTS: 12}, Final: true}, nil
	}, func(_ context.Context, v tl.Dynamic) error { seen = append(seen, v.Name); return nil })
	if e := eng.Apply(context.Background(), countedEvent("twelve", 12, 1)); e != nil {
		t.Fatal(e)
	}
	if fetched != 1 || !reflect.DeepEqual(seen, []string{"eleven", "twelve"}) {
		t.Fatalf("seen=%v fetched=%d", seen, fetched)
	}
}
func TestRecoveryDoesNotRecursivelyRecoverItsOwnPage(t *testing.T) {
	s, _ := New(Snapshot{PTS: 10})
	fetches := 0
	handled := 0
	eng, _ := NewEngine(s, func(_ context.Context, from Snapshot) (Difference, error) {
		fetches++
		if fetches > 1 {
			return Difference{}, errors.New("recursive recover")
		}
		return Difference{Updates: []tl.Dynamic{countedEvent("range", 16, 1)}, State: Snapshot{PTS: 16}, Final: true}, nil
	}, func(_ context.Context, v tl.Dynamic) error { handled++; return nil })
	if e := eng.Recover(context.Background()); e != nil {
		t.Fatal(e)
	}
	if fetches != 1 || handled != 1 || s.Snapshot().PTS != 16 {
		t.Fatalf("calls=%d,%d state=%+v", fetches, handled, s.Snapshot())
	}
}
func TestFreshCatchUpDoesNotReplayBeforeSubscription(t *testing.T) {
	state, _ := New(Snapshot{})
	caller := &fakeCaller{results: []tl.Dynamic{telegramStateValue(12, 5, 50, 2), {Name: "updates.differenceEmpty", Fields: map[string]any{"date": int32(51), "seq": int32(2)}}}}
	engine, _ := NewTelegramEngine(state, caller, nil, func(context.Context, tl.Dynamic) error { t.Fatal("unexpected startup replay"); return nil })
	if err := engine.CatchUp(context.Background()); err != nil {
		t.Fatal(err)
	}
	if caller.requests[0].Name != "updates.getState" || state.Snapshot() != (Snapshot{PTS: 12, QTS: 5, Date: 50, Seq: 2}) {
		t.Fatal(caller.requests, state.Snapshot())
	}
	if err := engine.CatchUp(context.Background()); err != nil {
		t.Fatal(err)
	}
	if caller.requests[1].Name != "updates.getDifference" || state.Snapshot().Date != 51 {
		t.Fatal(caller.requests, state.Snapshot())
	}
}

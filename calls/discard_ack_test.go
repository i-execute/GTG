package calls

import (
	"context"
	"errors"
	"testing"

	"github.com/i-execute/GTG/tl"
)

type discardCaller func(context.Context, tl.Dynamic) (tl.Dynamic, error)

func (f discardCaller) Call(ctx context.Context, r tl.Dynamic) (tl.Dynamic, error) { return f(ctx, r) }

func TestFailedDiscardIsNotReportedAsConfirmed(t *testing.T) {
	offline := errors.New("fixture offline")
	count := 0
	h := &Call{invoker: discardCaller(func(context.Context, tl.Dynamic) (tl.Dynamic, error) { count++; return tl.Dynamic{}, offline }), callID: 117, state: StateActive}
	end := func() error {
		return h.Discard(context.Background(), 0, tl.Dynamic{Name: "phoneCallDiscardReasonHangup"}, 0)
	}
	if e := end(); !errors.Is(e, offline) {
		t.Fatal("original transport failure lost", e)
	}
	if e := end(); !errors.Is(e, ErrDiscardUnconfirmed) {
		t.Fatal("unconfirmed end reported as success")
	}
	if e := h.OnDiscarded(tl.Dynamic{Name: "phoneCallDiscarded", Fields: map[string]any{"id": int64(118)}}); !errors.Is(e, ErrCall) {
		t.Fatal("unrelated end accepted")
	}
	if e := end(); !errors.Is(e, ErrDiscardUnconfirmed) {
		t.Fatal("unrelated update confirmed failed hangup")
	}
	if e := h.OnDiscarded(tl.Dynamic{Name: "phoneCallDiscarded", Fields: map[string]any{"id": int64(117)}}); e != nil {
		t.Fatal(e)
	}
	if e := end(); e != nil || count != 1 {
		t.Fatalf("confirmed end must be idempotent; calls=%d, err=%v", count, e)
	}
}

func TestInFlightDiscardDoesNotAcknowledgeASecondCaller(t *testing.T) {
	start, finish := make(chan struct{}), make(chan struct{})
	h := &Call{invoker: discardCaller(func(context.Context, tl.Dynamic) (tl.Dynamic, error) {
		close(start)
		<-finish
		return tl.Dynamic{Name: "updatesTooLong"}, nil
	}), callID: 91, state: StateActive}
	end := func() error {
		return h.Discard(context.Background(), 0, tl.Dynamic{Name: "phoneCallDiscardReasonHangup"}, 0)
	}
	done := make(chan error, 1)
	go func() { done <- end() }()
	<-start
	pending := end()
	close(finish)
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	if !errors.Is(pending, ErrDiscardUnconfirmed) {
		t.Fatal("request was reported accepted before caller got a response")
	}
	if e := end(); e != nil {
		t.Fatal("acknowledged request should be idempotent", e)
	}
}

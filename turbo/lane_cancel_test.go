package turbo

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

type phaseDial struct {
	open func(context.Context, int32) (FileClient, error)
}

func (d phaseDial) DialFileDC(ctx context.Context, dc int32) (FileClient, error) {
	return d.open(ctx, dc)
}

type phaseLane struct {
	save   func(context.Context) error
	closed atomic.Int32
}

func (l *phaseLane) SavePart(ctx context.Context, _ int64, _ int32, _ []byte) error {
	return l.save(ctx)
}
func (l *phaseLane) ReadPart(ctx context.Context, _ []byte, _ int64, _ int32) ([]byte, error) {
	return nil, l.save(ctx)
}
func (l *phaseLane) Close() error { l.closed.Add(1); return nil }

func TestLaneFailureCancelsSiblingAndRetainsCause(t *testing.T) {
	entered := make(chan struct{})
	cleanup := make(chan struct{})
	defer close(cleanup)
	failing := FloodError{Wait: time.Hour}
	first := &phaseLane{save: func(ctx context.Context) error {
		close(entered)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-cleanup:
			return context.Canceled
		}
	}}
	second := &phaseLane{save: func(ctx context.Context) error { <-entered; return failing }}
	sequence := []*phaseLane{first, second}
	d := phaseDial{func(context.Context, int32) (FileClient, error) {
		l := sequence[0]
		sequence = sequence[1:]
		return l, nil
	}}
	done := make(chan error, 1)
	go func() {
		_, e := Upload(t.Context(), d, UploadTarget{DC: 1, Data: payload(8192)}, Options{PartSize: 4096, Lanes: 2})
		done <- e
	}()
	select {
	case e := <-done:
		if !errors.Is(e, ErrFloodWait) || !errors.Is(e, failing) {
			t.Fatalf("lost cause: %v", e)
		}
	case <-time.After(time.Second):
		t.Fatal("sibling did not observe cancellation")
	}
	if first.closed.Load() != 1 || second.closed.Load() != 1 {
		t.Fatalf("close counts: %d,%d", first.closed.Load(), second.closed.Load())
	}
}

func TestDialCancellationOwnsReturnedLane(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var calls atomic.Int32
	result := &phaseLane{save: func(context.Context) error { t.Error("work after cancellation"); return nil }}
	d := phaseDial{func(context.Context, int32) (FileClient, error) { calls.Add(1); cancel(); return result, nil }}
	_, e := Upload(ctx, d, UploadTarget{DC: 2, Data: payload(8192)}, Options{PartSize: 4096, Lanes: 2})
	if !errors.Is(e, context.Canceled) || calls.Load() != 1 || result.closed.Load() != 1 {
		t.Fatalf("expected one closed lane, got %d,%d; %v", calls.Load(), result.closed.Load(), e)
	}
}

func TestDialFailureClosesPartialLane(t *testing.T) {
	cause := errors.New("dial setup failed")
	calls := 0
	l1, l2 := &phaseLane{}, &phaseLane{}
	d := phaseDial{func(context.Context, int32) (FileClient, error) {
		calls++
		if calls == 1 {
			return l1, nil
		}
		return l2, cause
	}}
	_, e := Upload(t.Context(), d, UploadTarget{DC: 2, Data: payload(8192)}, Options{PartSize: 4096, Lanes: 2})
	if !errors.Is(e, cause) || l1.closed.Load() != 1 || l2.closed.Load() != 1 {
		t.Fatalf("closes %d,%d err %v", l1.closed.Load(), l2.closed.Load(), e)
	}
}

func TestCanceledTransferDoesNotDial(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	calls := 0
	d := phaseDial{func(context.Context, int32) (FileClient, error) { calls++; return &phaseLane{}, nil }}
	_, _, e := Download(ctx, d, DownloadTarget{DC: 2, Size: 4096}, Options{PartSize: 4096})
	if !errors.Is(e, context.Canceled) || calls != 0 {
		t.Fatal(calls, e)
	}
}

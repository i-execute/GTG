package sched

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fixtureTimer struct {
	callback func()
	stopped  chan struct{}
	stop     sync.Once
}

func (x *fixtureTimer) Stop() bool {
	changed := false
	x.stop.Do(func() { close(x.stopped); changed = true })
	return changed
}

type fixtureSchedule struct {
	mu     sync.Mutex
	timers []*fixtureTimer
	waits  []time.Duration
}

func (x *fixtureSchedule) after(d time.Duration, callback func()) pendingTimer {
	tm := &fixtureTimer{callback: callback, stopped: make(chan struct{})}
	x.mu.Lock()
	defer x.mu.Unlock()
	x.timers = append(x.timers, tm)
	x.waits = append(x.waits, d)
	return tm
}

func (x *fixtureSchedule) snapshot() ([]*fixtureTimer, []time.Duration) {
	x.mu.Lock()
	defer x.mu.Unlock()
	return append([]*fixtureTimer(nil), x.timers...), append([]time.Duration(nil), x.waits...)
}

func (x *fixtureSchedule) first(t *testing.T) *fixtureTimer {
	t.Helper()
	timers, _ := x.snapshot()
	if len(timers) != 1 {
		t.Fatalf("expected one timer, got %d", len(timers))
	}
	return timers[0]
}

func waitSignal(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(3 * time.Second):
		t.Fatal("cancellation did not release a pending timer")
	}
}

func configureFiveMinutes(t *testing.T) (string, func() time.Time) {
	t.Helper()
	const name = "GTG_SCHED_LIFETIME_TEST_CRON"
	t.Setenv("GTG_SCHEMA_REFRESH_DISABLE", "0")
	t.Setenv(name, "*/5 * * * *")
	return name, func() time.Time { return time.Date(2026, 1, 1, 12, 1, 0, 0, time.UTC) }
}

func TestCancelStopsPendingTimer(t *testing.T) {
	key, now := configureFiveMinutes(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var dispatcher fixtureSchedule
	var calls atomic.Int32
	startAuto(ctx, key, func(context.Context) error { calls.Add(1); return nil }, now, dispatcher.after)
	timer := dispatcher.first(t)
	_, waits := dispatcher.snapshot()
	if waits[0] != 4*time.Minute {
		t.Fatalf("first tick in %s", waits[0])
	}
	cancel()
	waitSignal(t, timer.stopped)
	timer.callback()
	timers, _ := dispatcher.snapshot()
	if calls.Load() != 0 || len(timers) != 1 {
		t.Fatal("canceled or stale callback delivered a refresh")
	}
}

func TestCancelStopsRearmedTimer(t *testing.T) {
	key, now := configureFiveMinutes(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var dispatcher fixtureSchedule
	var calls atomic.Int32
	startAuto(ctx, key, func(context.Context) error { calls.Add(1); return nil }, now, dispatcher.after)
	first := dispatcher.first(t)
	first.callback()
	timers, _ := dispatcher.snapshot()
	if len(timers) != 2 || calls.Load() != 1 {
		t.Fatal("completed refresh did not rearm once")
	}
	cancel()
	waitSignal(t, timers[1].stopped)
	timers[1].callback()
	if calls.Load() != 1 {
		t.Fatal("canceled rearmed timer fired")
	}
}

func TestCancelDuringRefreshDoesNotRearm(t *testing.T) {
	key, now := configureFiveMinutes(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var dispatcher fixtureSchedule
	entered, finished := make(chan struct{}), make(chan struct{})
	startAuto(ctx, key, func(ctx context.Context) error { close(entered); <-ctx.Done(); return ctx.Err() }, now, dispatcher.after)
	first := dispatcher.first(t)
	go func() { first.callback(); close(finished) }()
	waitSignal(t, entered)
	cancel()
	waitSignal(t, finished)
	timers, _ := dispatcher.snapshot()
	if len(timers) != 1 {
		t.Fatal("refresh rearmed after context cancellation")
	}
}

func TestCancelWhileTimerIsBeingPublished(t *testing.T) {
	key, now := configureFiveMinutes(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	starting, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var dispatcher fixtureSchedule
	var calls atomic.Int32
	go func() {
		startAuto(ctx, key, func(context.Context) error { calls.Add(1); return nil }, now,
			func(d time.Duration, fn func()) pendingTimer {
				close(starting)
				<-release
				return dispatcher.after(d, fn)
			})
		close(done)
	}()
	waitSignal(t, starting)
	cancel()
	close(release)
	waitSignal(t, done)
	timer := dispatcher.first(t)
	waitSignal(t, timer.stopped)
	timer.callback()
	if calls.Load() != 0 {
		t.Fatal("racing canceled timer was delivered")
	}
}

func TestCanceledOrDisabledScheduleCreatesNoTimer(t *testing.T) {
	key, now := configureFiveMinutes(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var dispatcher fixtureSchedule
	f := func(context.Context) error { return nil }
	startAuto(ctx, key, f, now, dispatcher.after)
	t.Setenv("GTG_SCHEMA_REFRESH_DISABLE", "1")
	startAuto(context.Background(), key, f, now, dispatcher.after)
	timers, _ := dispatcher.snapshot()
	if len(timers) != 0 {
		t.Fatal("disabled or canceled schedule retained a timer")
	}
}

package client

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func blockedFileClient(t *testing.T, async bool) (*Managed, chan struct{}, func(), *atomic.Int32) {
	t.Helper()
	entered, release := make(chan struct{}), make(chan struct{})
	var entry, unblock sync.Once
	_, native, cfg := startFakeClient(t, func(q tl.Dynamic) ([]byte, error) {
		if q.Name != "help.getAppConfig" {
			return bootstrap.FakeDefaultResult(q.Name)
		}
		entry.Do(func() { close(entered) })
		<-release
		return schema.Builtin().Encode(tl.Dynamic{Name: "help.appConfig", Fields: map[string]any{"hash": int32(7), "config": tl.Dynamic{Name: "jsonNull"}}})
	})
	_ = native.Close()
	if async {
		cfg.UpdateBuffer = 8
	}
	dials := new(atomic.Int32)
	x, err := NewManaged(cfg, func(ctx context.Context, c Config) (RPCSession, error) { dials.Add(1); return Dial(ctx, c) }, nil, RetryPolicy{MaxAttempts: 1})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = x.Close() })
	done := func() { unblock.Do(func() { close(release) }) }
	t.Cleanup(done)
	return x, entered, done, dials
}

func TestInterruptedSyncRequestRetiresClosedTransport(t *testing.T) {
	m, entered, release, dials := blockedFileClient(t, false)
	wall, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()
	ctx, cancel := context.WithCancel(wall)
	defer cancel()
	done := make(chan error, 1)
	go func() { _, e := m.InvokeAny(ctx, "help.getAppConfig", Params{"hash": int32(7)}); done <- e }()
	select {
	case <-entered:
	case <-wall.Done():
		t.Fatal(wall.Err())
	}
	cancel()
	select {
	case e := <-done:
		if !errors.Is(e, context.Canceled) {
			t.Fatal(e)
		}
	case <-wall.Done():
		t.Fatal(wall.Err())
	}
	release()
	if err := m.Ping(wall, 11); err != nil || dials.Load() != 2 {
		t.Fatalf("first operation after interrupted sync frame: dials=%d err=%v", dials.Load(), err)
	}
}

func TestCanceledAsyncPingDoesNotWaitForUnrelatedRPC(t *testing.T) {
	m, entered, release, dials := blockedFileClient(t, true)
	wall, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()
	first := make(chan error, 1)
	go func() { _, e := m.InvokeAny(wall, "help.getAppConfig", Params{"hash": int32(7)}); first <- e }()
	select {
	case <-entered:
	case <-wall.Done():
		t.Fatal(wall.Err())
	}
	ctx, cancel := context.WithCancel(wall)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- m.Ping(ctx, 73) }()
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
wait:
	for {
		for _, d := range m.DiagSnapshot() {
			if d.Direction == "out" && d.Constructor == 0xf3427b8c {
				break wait
			}
		}
		select {
		case <-tick.C:
		case <-wall.Done():
			t.Fatal("ping did not reach local socket")
		}
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(750 * time.Millisecond):
		release()
		<-done
		t.Fatal("canceled ping held behind another RPC")
	}
	release()
	if err := <-first; err != nil {
		t.Fatal("unrelated response lost:", err)
	}
	if err := m.Ping(wall, 74); err != nil || dials.Load() != 1 {
		t.Fatalf("shared async session was discarded: dials=%d err=%v", dials.Load(), err)
	}
}

package client

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/i-execute/GTG/internal/bootstrap"
)

func TestCancelPollingLeavesHealthyManagedGeneration(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var dials atomic.Int32
		stream := &Client{stream: new(bootstrap.Stream)}
		m, err := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) { dials.Add(1); return stream, nil }, nil, RetryPolicy{})
		if err != nil {
			t.Fatal(err)
		}
		defer m.Close()
		if err = m.Connect(t.Context()); err != nil {
			t.Fatal(err)
		}
		initial := m.live.Load()
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan error, 1)
		go func() { done <- m.PollPush(ctx) }()
		synctest.Wait()
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Fatalf("poll cancellation = %v", err)
		}
		if m.live.Load() != initial {
			t.Fatal("canceling a single local update wait disconnected the shared session")
		}
		if err = m.Connect(t.Context()); err != nil || dials.Load() != 1 {
			t.Fatalf("reconnects=%d err=%v", dials.Load(), err)
		}
	})
}

func TestStopPollingKeepsWireSessionAndPendingUpdate(t *testing.T) {
	server, native, cfg := startFakeClient(t, nil)
	if err := native.Close(); err != nil {
		t.Fatal(err)
	}
	cfg.UpdateBuffer = 8
	var dials atomic.Int32
	m, err := NewManaged(cfg, func(ctx context.Context, c Config) (RPCSession, error) { dials.Add(1); return Dial(ctx, c) }, nil, RetryPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()
	if err = m.Ping(ctx, 21); err != nil {
		t.Fatal(err)
	}
	// PollPush on an idle queue waits in user space, without reading a socket.
	// Keep the socket around to push an event after each reader goes away.
	for i := range 5 {
		poll, cancel := context.WithCancel(ctx)
		started := make(chan struct{})
		go func() { <-started; time.Sleep(time.Millisecond); cancel() }()
		close(started)
		err = m.PollPush(poll)
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
		if err = m.Ping(ctx, uint64(i+22)); err != nil {
			t.Fatal(err)
		}
	}
	if dials.Load() != 1 {
		t.Fatalf("stopping an empty listener opened %d sessions", dials.Load())
	}
	u, err := bootstrap.FakeUpdateNewMessage(42, 123, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err = server.Push(u); err != nil {
		t.Fatal(err)
	}
	obj, err := m.NextUpdate(ctx)
	if err != nil || obj.Object() == nil || obj.Object().Plan().Name != "updateNewMessage" {
		t.Fatal(obj, err)
	}
}

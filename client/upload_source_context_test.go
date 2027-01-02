package client

import (
	"context"
	"errors"
	"github.com/i-execute/GTG/tlpack"
	"sync/atomic"
	"testing"
	"time"
)

type contextUploadSource struct {
	started chan struct{}
	regular atomic.Bool
	closed  atomic.Bool
}

func (s *contextUploadSource) Read([]byte) (int, error) {
	s.regular.Store(true)
	return 0, errors.New("source requires operation context")
}
func (s *contextUploadSource) ReadContext(ctx context.Context, p []byte) (int, error) {
	close(s.started)
	<-ctx.Done()
	return 0, ctx.Err()
}
func (s *contextUploadSource) Close() error { s.closed.Store(true); return nil }
func TestTurboUploadCancelsContextAwareSourceWithoutClosingIt(t *testing.T) {
	src := &contextUploadSource{started: make(chan struct{})}
	ready := make(chan struct{})
	close(ready)
	m, e := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) {
		plan, _ := builtinSnapshot().Registry.PlanByName("boolTrue")
		return &budgetTestSession{gate: ready, ack: tlpack.NewObject(plan)}, nil
	}, nil, RetryPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer m.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	dial := func(context.Context, Config) (RPCSession, error) { return &budgetTestSession{gate: ready}, nil }
	fail := make(chan error, 1)
	go func() {
		_, e := TurboUpload(ctx, m, "source.bin", src, 4096, TransferOptions{PartSize: 4096, ConnectionsPerDC: 1, Dialer: dial})
		fail <- e
	}()
	select {
	case <-src.started:
		cancel()
	case e := <-fail:
		t.Fatalf("upload ended before reading via context: %v", e)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	select {
	case e := <-fail:
		if !errors.Is(e, context.Canceled) {
			t.Fatal(e)
		}
	case <-time.After(time.Second):
		t.Fatal("blocked upload")
	}
	if src.regular.Load() || src.closed.Load() {
		t.Fatal("library used context-free read or closed the caller's source")
	}
}

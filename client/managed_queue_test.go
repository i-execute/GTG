package client

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

type queueBlockedSession struct {
	entered, release chan struct{}
	once             sync.Once
}

func (s *queueBlockedSession) Call(ctx context.Context, _ tl.Dynamic) (tl.Dynamic, error) {
	s.once.Do(func() { close(s.entered) })
	select {
	case <-ctx.Done():
		return tl.Dynamic{}, ctx.Err()
	case <-s.release:
		return tl.Dynamic{Name: "boolTrue"}, nil
	}
}
func (s *queueBlockedSession) InvokeObject(ctx context.Context, _ string, _ map[string]tlpack.Value) (*ObjectResult, error) {
	_, err := s.Call(ctx, tl.Dynamic{})
	return &ObjectResult{}, err
}
func (*queueBlockedSession) Ping(uint64) error { return nil }
func (*queueBlockedSession) Close() error      { return nil }

func TestManagedQueuedCallsHonorCancellation(t *testing.T) {
	for _, kind := range []string{"call", "invoke", "object", "ping", "updates"} {
		t.Run(kind, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				session := &queueBlockedSession{entered: make(chan struct{}), release: make(chan struct{})}
				x, err := NewManaged(Config{Endpoint: "127.0.0.1:1", AuthKey: make([]byte, 256)}, func(context.Context, Config) (RPCSession, error) { return session, nil }, nil, RetryPolicy{})
				if err != nil {
					t.Fatal(err)
				}
				defer x.Close()
				ctx, cancel := context.WithCancel(context.Background())
				first := make(chan error, 1)
				go func() { _, err := x.Call(ctx, tl.Dynamic{Name: "help.getNearestDc"}); first <- err }()
				defer func() { close(session.release); cancel(); <-first }()
				select {
				case <-session.entered:
				case <-time.After(time.Second):
					t.Fatal("first RPC did not start")
				}
				short, stop := context.WithTimeout(ctx, 20*time.Millisecond)
				defer stop()
				done := make(chan error, 1)
				go func() {
					var err error
					switch kind {
					case "call":
						_, err = x.Call(short, tl.Dynamic{Name: "help.getNearestDc"})
					case "invoke":
						_, err = x.Invoke(short, "help.getNearestDc", nil)
					case "object":
						_, err = x.InvokeObject(short, "help.getNearestDc", nil)
					case "ping":
						err = x.Ping(short, 7)
					case "updates":
						_, err = x.NextUpdate(short)
					}
					done <- err
				}()
				select {
				case err := <-done:
					if !errors.Is(err, context.DeadlineExceeded) {
						t.Fatal("queued cancellation", err)
					}
				case <-time.After(300 * time.Millisecond):
					t.Fatal("queued call ignored its deadline")
				}
			})
		})
	}
}

func TestManagedConstructorsDoNotWaitForRPC(t *testing.T) {
	session := &queueBlockedSession{entered: make(chan struct{}), release: make(chan struct{})}
	x, err := NewManaged(Config{Endpoint: "127.0.0.1:1", AuthKey: make([]byte, 256)}, func(context.Context, Config) (RPCSession, error) { return session, nil }, nil, RetryPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()
	ctx, cancel := context.WithCancel(context.Background())
	first := make(chan error, 1)
	go func() { _, err := x.Call(ctx, tl.Dynamic{Name: "help.getNearestDc"}); first <- err }()
	defer func() { close(session.release); cancel(); <-first }()
	select {
	case <-session.entered:
	case <-time.After(time.Second):
		t.Fatal("first RPC did not start")
	}
	done := make(chan error, 1)
	go func() { _, err := x.BuildObject("inputUserSelf", nil); done <- err }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(300 * time.Millisecond):
		t.Fatal("constructor building waited for a network operation")
	}
}

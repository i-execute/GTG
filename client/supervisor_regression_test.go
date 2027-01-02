package client

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/i-execute/GTG/tl"
)

type supervisorSession struct {
	pingErr error
}

func (s *supervisorSession) Call(context.Context, tl.Dynamic) (tl.Dynamic, error) {
	return tl.Dynamic{}, nil
}
func (s *supervisorSession) Ping(uint64) error { return s.pingErr }
func (s *supervisorSession) Close() error      { return nil }

func TestSupervisorStopsOnClientClose(t *testing.T) {
	for _, phase := range []string{"idle", "backoff", "already-closed", "keepalive"} {
		t.Run(phase, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				x, err := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) {
					if phase == "backoff" {
						return nil, errors.New("temporarily offline")
					}
					return &supervisorSession{}, nil
				}, nil, RetryPolicy{})
				if err != nil {
					t.Fatal(err)
				}
				ctx, cancel := context.WithTimeout(context.Background(), time.Second)
				defer cancel()
				defer x.Close()
				ready := make(chan struct{}, 1)
				mark := func() {
					select {
					case ready <- struct{}{}:
					default:
					}
				}
				if phase == "already-closed" || phase == "keepalive" {
					_ = x.Close()
					mark()
				}
				done := make(chan error, 1)
				go func() {
					if phase == "keepalive" {
						done <- x.KeepAlive(ctx, time.Hour)
						return
					}
					done <- x.RunLifecycle(ctx, LifecycleOptions{PingInterval: time.Hour, InitialBackoff: time.Hour, OnConnect: mark, OnDisconnect: func(error) { mark() }})
				}()
				select {
				case <-ready:
				case <-ctx.Done():
					t.Fatal("supervisor did not start")
				}
				if err := x.Close(); err != nil {
					t.Fatal(err)
				}
				select {
				case err := <-done:
					if !errors.Is(err, context.Canceled) {
						t.Fatalf("close result: %v", err)
					}
				case <-time.After(150 * time.Millisecond):
					cancel()
					<-done
					t.Fatal("supervisor kept running after Close")
				}
			})
		})
	}
}

func TestSupervisorReturnsTerminalTransportStatus(t *testing.T) {
	for _, source := range []string{"dial", "ping"} {
		for _, code := range []int32{-403, -404, -429, -444} {
			t.Run(fmt.Sprintf("%s/%d", source, code), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					var dials, disconnects atomic.Int32
					status := &TransportError{Code: code}
					x, err := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) {
						if dials.Add(1) > 1 {
							return nil, errors.New("unexpected redial")
						}
						if source == "dial" {
							return nil, fmt.Errorf("connect: %w", status)
						}
						return &supervisorSession{pingErr: fmt.Errorf("ping: %w", status)}, nil
					}, nil, RetryPolicy{})
					if err != nil {
						t.Fatal(err)
					}
					defer x.Close()
					ctx, stop := context.WithTimeout(context.Background(), 100*time.Millisecond)
					defer stop()
					err = x.RunLifecycle(ctx, LifecycleOptions{PingInterval: time.Millisecond, InitialBackoff: time.Millisecond, OnDisconnect: func(error) { disconnects.Add(1) }})
					if !errors.Is(err, status) || dials.Load() != 1 || disconnects.Load() != 1 {
						t.Fatalf("err=%v dials=%d disconnects=%d", err, dials.Load(), disconnects.Load())
					}
				})
			})
		}
	}
}

func TestManagedLastAttemptReturnsFloodWaitPromptly(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		status := &RPCError{Code: 420, Message: "FLOOD_WAIT_3", FloodWait: 3}
		x, err := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) {
			return &fakeSession{call: func(context.Context, tl.Dynamic) (tl.Dynamic, error) { return tl.Dynamic{}, status }}, nil
		}, nil, RetryPolicy{MaxAttempts: 1, MaxFloodWait: 5 * time.Second})
		if err != nil {
			t.Fatal(err)
		}
		defer x.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		_, err = x.Call(ctx, tl.Dynamic{Name: "test"})
		if !errors.Is(err, status) || time.Since(start) != 0 {
			t.Fatalf("expected original RPC flood wait, got %v", err)
		}
	})
}

type flappingTestSession struct {
	pings        int
	healthyFirst bool
}

func (s *flappingTestSession) Call(context.Context, tl.Dynamic) (tl.Dynamic, error) {
	return tl.Dynamic{}, nil
}
func (s *flappingTestSession) Ping(uint64) error {
	s.pings++
	if s.healthyFirst && s.pings == 1 {
		return nil
	}
	return errors.New("connection dropped")
}
func (s *flappingTestSession) Close() error { return nil }

func TestLifecycleBackoffWaitsForHealthyPing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var dials []time.Duration
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		x, err := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) {
			dials = append(dials, time.Since(start))
			return &flappingTestSession{healthyFirst: len(dials) == 4}, nil
		}, nil, RetryPolicy{})
		if err != nil {
			t.Fatal(err)
		}
		defer x.Close()
		err = x.RunLifecycle(ctx, LifecycleOptions{PingInterval: time.Millisecond, InitialBackoff: 10 * time.Millisecond, MaxBackoff: 25 * time.Millisecond, OnConnect: func() {
			if len(dials) == 5 {
				cancel()
			}
		}})
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
		want := []time.Duration{0, 11 * time.Millisecond, 32 * time.Millisecond, 58 * time.Millisecond, 70 * time.Millisecond}
		if !slices.Equal(dials, want) {
			t.Fatalf("dial times %v, want %v", dials, want)
		}
	})
}

func TestSupervisorKeepsConnectionRestoredByHandler(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var dials int
		x, err := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) {
			dials++
			return &flappingTestSession{}, nil
		}, nil, RetryPolicy{})
		if err != nil {
			t.Fatal(err)
		}
		defer x.Close()
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		var connects int
		err = x.RunLifecycle(ctx, LifecycleOptions{PingInterval: time.Millisecond, InitialBackoff: time.Millisecond,
			OnDisconnect: func(error) {
				if err := x.Connect(ctx); err != nil {
					t.Fatal(err)
				}
			},
			OnConnect: func() {
				connects++
				if connects == 2 {
					cancel()
				}
			},
		})
		if !errors.Is(err, context.Canceled) || dials != 2 {
			t.Fatalf("err=%v, dialed %d generations", err, dials)
		}
	})
}

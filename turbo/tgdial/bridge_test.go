package tgdial

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func TestBridgeOwnedByHomeAndDialerOnly(t *testing.T) {
	primary := fileHandler(t, func(q tl.Dynamic) ([]byte, error) { return bootstrap.FakeDefaultResult(q.Name) }).connection
	a := fileHandler(t, func(q tl.Dynamic) ([]byte, error) { return bootstrap.FakeDefaultResult(q.Name) }).connection
	b := fileHandler(t, func(q tl.Dynamic) ([]byte, error) { return bootstrap.FakeDefaultResult(q.Name) }).connection
	d := New(primary, 1, nil, nil, Options{})
	defer d.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	var calls atomic.Int32
	gate := make(chan struct{})
	started := make(chan struct{})
	open := func(ctx context.Context, home int32) (*bridgeSession, error) {
		calls.Add(1)
		if home == 2 {
			close(started)
			select {
			case <-gate:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
			return &bridgeSession{client: a}, nil
		}
		return &bridgeSession{client: b}, nil
	}
	type result struct {
		b *bridgeSession
		e error
	}
	dones := make(chan result, 6)
	for range 6 {
		go func() { b, e := d.bridgeFor(ctx, 2, open); dones <- result{b, e} }()
	}
	<-started
	stopEarly, stop := context.WithCancel(ctx)
	stop()
	if _, e := d.bridgeFor(stopEarly, 2, open); !errors.Is(e, context.Canceled) {
		t.Fatalf("canceled waiter: %v", e)
	}
	other, e := d.bridgeFor(ctx, 5, open)
	if e != nil || other.client != b {
		t.Fatal(other, e)
	}
	close(gate)
	for range 6 {
		res := <-dones
		if res.e != nil || res.b.client != a {
			t.Fatal(res)
		}
	}
	if calls.Load() != 2 {
		t.Fatalf("opened %d bridges", calls.Load())
	}
	if e := d.Close(); e != nil {
		t.Fatal(e)
	}
	if e := d.Close(); e != nil {
		t.Fatal(e)
	}
	if e := a.PingContext(ctx, 1); e == nil {
		t.Fatal("home 2 kept open")
	}
	if e := b.PingContext(ctx, 1); e == nil {
		t.Fatal("home 5 kept open")
	}
	if e := primary.PingContext(ctx, 1); e != nil {
		t.Fatal("closed caller-owned primary", e)
	}
	if _, e := d.DialFileDC(ctx, 2); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
}
func TestBridgeCanRetryAfterFailedOpenAndCloseLateDial(t *testing.T) {
	d := New(nil, 1, nil, nil, Options{})
	e0 := errors.New("mock unavailable")
	if _, e := d.bridgeFor(t.Context(), 2, func(context.Context, int32) (*bridgeSession, error) { return nil, e0 }); !errors.Is(e, e0) {
		t.Fatal(e)
	}
	bridge := fileHandler(t, func(q tl.Dynamic) ([]byte, error) { return bootstrap.FakeDefaultResult(q.Name) }).connection
	op, finish, e := d.operation(t.Context())
	if e != nil {
		t.Fatal(e)
	}
	defer finish()
	entered := make(chan struct{})
	late := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, e := d.bridgeFor(op, 2, func(ctx context.Context, home int32) (*bridgeSession, error) {
			close(entered)
			<-late
			return &bridgeSession{client: bridge}, nil
		})
		done <- e
	}()
	<-entered
	if e := d.Close(); e != nil {
		t.Fatal(e)
	}
	select {
	case <-op.Done():
	case <-time.After(time.Second):
		t.Fatal("in-flight open not canceled")
	}
	close(late)
	if e := <-done; !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	if e := bridge.PingContext(t.Context(), 7); e == nil {
		t.Fatal("late connection leaked")
	}
}
func TestBridgeDoesNotAuthenticateOutsideBotHomeMigration(t *testing.T) {
	for _, tc := range []struct {
		code       int32
		msg, token string
	}{{400, "USER_MIGRATE_5", "fixture"}, {303, "FILE_MIGRATE_5", "fixture"}, {303, "PHONE_MIGRATE_5", "fixture"}, {303, "USER_MIGRATE_5", ""}, {500, "DC_ID_INVALID", "fixture"}} {
		t.Run(fmt.Sprintf("%d_%s_%t", tc.code, tc.msg, tc.token != ""), func(t *testing.T) {
			c := fileHandler(t, func(q tl.Dynamic) ([]byte, error) {
				if q.Name == "auth.exportAuthorization" {
					return schema.Builtin().Encode(tl.Dynamic{Name: "rpc_error", Fields: map[string]any{"error_code": tc.code, "error_message": tc.msg}})
				}
				return bootstrap.FakeDefaultResult(q.Name)
			}).connection
			d := New(c, 1, nil, map[int32]string{2: "127.0.0.1:0"}, Options{SourceDC: 2, BotToken: tc.token, FallbackKey: make([]byte, 256)})
			defer d.Close()
			_, e := d.DialFileDC(t.Context(), 2)
			var rpc *client.RPCError
			if !errors.As(e, &rpc) || rpc.Code != int(tc.code) || rpc.Message != tc.msg {
				t.Fatal(e)
			}
		})
	}
}

type waitObservedContext struct {
	context.Context
	signal chan struct{}
	once   atomic.Bool
}

func (c *waitObservedContext) Done() <-chan struct{} {
	if c.once.CompareAndSwap(false, true) {
		close(c.signal)
	}
	return c.Context.Done()
}
func TestWaitingFileLaneRetriesWhenBridgeOwnerCanceled(t *testing.T) {
	d := New(nil, 1, nil, nil, Options{})
	defer d.Close()
	leader, stop := context.WithCancel(t.Context())
	defer stop()
	started := make(chan struct{})
	first := make(chan error, 1)
	var attempts atomic.Int32
	open := func(ctx context.Context, h int32) (*bridgeSession, error) {
		if attempts.Add(1) == 1 {
			close(started)
			<-ctx.Done()
			return nil, ctx.Err()
		}
		return &bridgeSession{}, nil
	}
	go func() { _, e := d.bridgeFor(leader, 4, open); first <- e }()
	<-started
	waiter := &waitObservedContext{Context: t.Context(), signal: make(chan struct{})}
	second := make(chan error, 1)
	go func() { _, e := d.bridgeFor(waiter, 4, open); second <- e }()
	<-waiter.signal
	stop()
	if e := <-first; !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	if e := <-second; e != nil || attempts.Load() != 2 {
		t.Fatal(e, attempts.Load())
	}
	if _, e := d.bridgeFor(t.Context(), 4, open); e != nil || attempts.Load() != 2 {
		t.Fatal(e, attempts.Load())
	}
}

package client

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

type rejectingSchemaSession struct {
	fakeSession
	err error
}

func (s *rejectingSchemaSession) SetSchema(*tl.Schema, int) error { return s.err }

func TestManagedSchemaFailureIsTransactional(t *testing.T) {
	want := errors.New("schema rejected")
	x, err := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) { return nil, want }, nil, RetryPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()
	old := schema.Builtin()
	if err = x.SetSchema(old, 237); err != nil {
		t.Fatal(err)
	}
	x.session = &rejectingSchemaSession{err: want}
	if err = x.SetSchema(old, 238); !errors.Is(err, want) {
		t.Fatal(err)
	}
	if x.ActiveSchema() != old || x.ActiveLayer() != 237 {
		t.Fatal("rejected schema modified managed state")
	}
}

func TestManagedSchemaFailureClosesRestoredSession(t *testing.T) {
	want := errors.New("schema rejected on reconnect")
	s := &rejectingSchemaSession{err: want}
	x, err := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) { return s, nil }, nil, RetryPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()
	if err = x.SetSchema(schema.Builtin(), 237); err != nil {
		t.Fatal(err)
	}
	_, err = x.Call(context.Background(), tl.Dynamic{Name: "help.getConfig"})
	if !errors.Is(err, want) || s.closed != 1 || x.session != nil {
		t.Fatalf("err=%v closes=%d retained=%v", err, s.closed, x.session != nil)
	}
}

func TestManagedCloseCancelsActiveCall(t *testing.T) {
	entered := make(chan struct{})
	s := &fakeSession{call: func(ctx context.Context, _ tl.Dynamic) (tl.Dynamic, error) {
		close(entered)
		<-ctx.Done()
		return tl.Dynamic{}, ctx.Err()
	}}
	dials := 0
	x, err := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) { dials++; return s, nil }, nil, RetryPolicy{MaxAttempts: 3})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer x.Close()
	done := make(chan error, 1)
	go func() { _, err := x.Call(ctx, tl.Dynamic{Name: "help.getConfig"}); done <- err }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("call did not start")
	}
	closed := make(chan error, 1)
	go func() { closed <- x.Close() }()
	select {
	case err := <-closed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(500 * time.Millisecond):
		cancel()
		<-closed
		t.Fatal("managed Close did not cancel active call")
	}
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if dials != 1 || s.closed != 1 {
		t.Fatalf("cancelled call retried: dials=%d closes=%d", dials, s.closed)
	}
}

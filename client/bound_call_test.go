package client

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func TestBoundNativeCallNeverSendsAfterSchemaReplacedOrRestored(t *testing.T) {
	var count atomic.Int32
	_, c, _ := startFakeClient(t, func(q tl.Dynamic) ([]byte, error) {
		if q.Name == "help.getNearestDc" {
			count.Add(1)
		}
		return bootstrap.FakeDefaultResult(q.Name)
	})
	q := tl.Dynamic{Name: "help.getNearestDc"}
	active, send := c.BindSchema()
	if active != c.ActiveSchema() {
		t.Fatal("bound a different schema")
	}
	if _, err := send(t.Context(), q); err != nil || count.Load() != 1 {
		t.Fatal(err, count.Load())
	}
	layer := c.ActiveLayer()
	if err := c.SetSchema(active, layer+1); err != nil {
		t.Fatal(err)
	}
	if err := c.SetSchema(active, layer); err != nil {
		t.Fatal(err)
	}
	if _, err := send(t.Context(), q); !errors.Is(err, ErrSchemaChanged) || count.Load() != 1 {
		t.Fatal(err, count.Load())
	}
	_, next := c.BindSchema()
	if _, err := next(t.Context(), q); err != nil || count.Load() != 2 {
		t.Fatal(err, count.Load())
	}
}

func TestBoundManagedDoesNotDialForStaleSchema(t *testing.T) {
	var dials int
	m, e := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) { dials++; return nil, ErrLifecycle }, nil, RetryPolicy{MaxAttempts: 4})
	if e != nil {
		t.Fatal(e)
	}
	defer m.Close()
	active, send := m.BindSchema()
	if e = m.SetSchema(active, m.ActiveLayer()+1); e != nil {
		t.Fatal(e)
	}
	if _, e = send(t.Context(), tl.Dynamic{Name: "help.getConfig"}); !errors.Is(e, ErrSchemaChanged) || dials != 0 {
		t.Fatal(e, dials)
	}
}

func TestBoundManagedCustomCannotFallBackToUnsafeCall(t *testing.T) {
	sent, dials := 0, 0
	s := &fakeSession{call: func(context.Context, tl.Dynamic) (tl.Dynamic, error) { sent++; return tl.Dynamic{}, nil }}
	m, e := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) { dials++; return s, nil }, nil, RetryPolicy{MaxAttempts: 4})
	if e != nil {
		t.Fatal(e)
	}
	defer m.Close()
	_, send := m.BindSchema()
	q := tl.Dynamic{Name: "help.getConfig"}
	if _, e = send(t.Context(), q); !errors.Is(e, ErrSchemaBindingUnsupported) || dials != 1 || sent != 0 {
		t.Fatal(e, dials, sent)
	}
	if _, e = m.Call(t.Context(), q); e != nil || dials != 1 || sent != 1 {
		t.Fatal(e, dials, sent)
	}
}

type boundFakeSession struct {
	fakeSession
	active *tl.Schema
}

func (f *boundFakeSession) SetSchema(active *tl.Schema, _ int) error { f.active = active; return nil }
func (f *boundFakeSession) BindSchema() (*tl.Schema, func(context.Context, tl.Dynamic) (tl.Dynamic, error)) {
	return f.active, f.Call
}

func TestBoundManagedRechecksCustomSessionIdentity(t *testing.T) {
	sent := 0
	s := &boundFakeSession{active: schema.Builtin(), fakeSession: fakeSession{call: func(context.Context, tl.Dynamic) (tl.Dynamic, error) { sent++; return tl.Dynamic{Name: "ok"}, nil }}}
	m, e := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) { return s, nil }, nil, RetryPolicy{MaxAttempts: 3})
	if e != nil {
		t.Fatal(e)
	}
	defer m.Close()
	_, send := m.BindSchema()
	q := tl.Dynamic{Name: "help.getConfig"}
	if g, e := send(t.Context(), q); e != nil || g.Name != "ok" || sent != 1 {
		t.Fatal(g, e, sent)
	}
	other, e := tl.Build(s.active.Declarations())
	if e != nil {
		t.Fatal(e)
	}
	s.active = other
	if _, e = send(t.Context(), q); !errors.Is(e, ErrSchemaChanged) || sent != 1 {
		t.Fatal(e, sent)
	}
}

func TestBoundNativeQueuedRequestSeesInterveningAdoption(t *testing.T) {
	var count atomic.Int32
	_, c, _ := startFakeClient(t, func(q tl.Dynamic) ([]byte, error) {
		if q.Name == "help.getNearestDc" {
			count.Add(1)
		}
		return bootstrap.FakeDefaultResult(q.Name)
	})
	if _, e := c.GetConfig(t.Context()); e != nil {
		t.Fatal(e)
	}
	previous := c.lifetime
	c.lifetime = nil
	defer func() { c.lifetime = previous }()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	queued := &schemaQueueContext{Context: ctx, queued: make(chan struct{}), resume: make(chan struct{})}
	active, send := c.BindSchema()
	done := make(chan error, 1)
	go func() { _, e := send(queued, tl.Dynamic{Name: "help.getNearestDc"}); done <- e }()
	select {
	case <-queued.queued:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if e := c.SetSchema(active, c.ActiveLayer()+1); e != nil {
		t.Fatal(e)
	}
	close(queued.resume)
	select {
	case e := <-done:
		if !errors.Is(e, ErrSchemaChanged) || count.Load() != 0 {
			t.Fatal(e, count.Load())
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

func TestBoundManagedNativeUsesCurrentGenerationAfterReconnect(t *testing.T) {
	var count atomic.Int32
	_, m := startFakeManaged(t, func(q tl.Dynamic) ([]byte, error) {
		if q.Name == "help.getNearestDc" {
			count.Add(1)
		}
		return bootstrap.FakeDefaultResult(q.Name)
	}, nil)
	if e := m.Connect(t.Context()); e != nil {
		t.Fatal(e)
	}
	q := tl.Dynamic{Name: "help.getNearestDc"}
	active, send := m.BindSchema()
	if _, e := send(t.Context(), q); e != nil || count.Load() != 1 {
		t.Fatal(e, count.Load())
	}
	if e := m.SetSchema(active, m.ActiveLayer()+1); e != nil {
		t.Fatal(e)
	}
	if _, e := send(t.Context(), q); !errors.Is(e, ErrSchemaChanged) || count.Load() != 1 {
		t.Fatal(e, count.Load())
	}
	_, next := m.BindSchema()
	if _, e := next(t.Context(), q); e != nil || count.Load() != 2 {
		t.Fatal(e, count.Load())
	}
	m.dropGeneration(m.live.Load().gen)
	if _, e := next(t.Context(), q); e != nil || count.Load() != 3 {
		t.Fatal(e, count.Load())
	}
}

func TestBoundManagedRetryNeverRebasesPayload(t *testing.T) {
	sent := make(chan struct{})
	var calls, dials atomic.Int32
	active := schema.Builtin()
	dial := func(context.Context, Config) (RPCSession, error) {
		dials.Add(1)
		return &boundFakeSession{active: active, fakeSession: fakeSession{call: func(context.Context, tl.Dynamic) (tl.Dynamic, error) {
			if calls.Add(1) == 1 {
				close(sent)
				return tl.Dynamic{}, &RPCError{Code: 420, Message: "FLOOD_WAIT_1", FloodWait: 1}
			}
			return tl.Dynamic{}, nil
		}}}, nil
	}
	m, e := NewManaged(managedConfig(), dial, nil, RetryPolicy{MaxAttempts: 3, MaxFloodWait: 2 * time.Second})
	if e != nil {
		t.Fatal(e)
	}
	defer m.Close()
	_, send := m.BindSchema()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := send(ctx, tl.Dynamic{Name: "help.getNearestDc"}); done <- err }()
	select {
	case <-sent:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	for {
		e := m.SetSchema(active, m.ActiveLayer()+1)
		if e == nil {
			break
		}
		if !errors.Is(e, ErrSchemaBusy) {
			t.Fatal(e)
		}
		if e := waitContext(ctx, time.Millisecond); e != nil {
			t.Fatal(e)
		}
	}
	select {
	case err := <-done:
		if !errors.Is(err, ErrSchemaChanged) || calls.Load() != 1 || dials.Load() != 1 {
			t.Fatal(err, calls.Load(), dials.Load())
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

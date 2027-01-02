package client

import (
	"context"
	"errors"
	"testing"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

type objectSessionFake struct {
	fakeSession
	schema  *tl.Schema
	layer   int
	failure error
}

func (s *objectSessionFake) SetSchema(schema *tl.Schema, layer int) error {
	s.schema, s.layer = schema, layer
	return nil
}
func (s *objectSessionFake) InvokeObject(_ context.Context, name string, _ map[string]tlpack.Value) (*ObjectResult, error) {
	if s.failure != nil {
		return nil, s.failure
	}
	if s.schema == nil {
		return nil, ErrParam
	}
	if _, ok := s.schema.Declaration(name); !ok {
		return nil, ErrParam
	}
	plan, _ := (*Client)(nil).registryNow().PlanByName("boolTrue")
	return &ObjectResult{object: tlpack.NewObject(plan)}, nil
}

func TestManagedObjectReconnectRestoresAcceptedSchema(t *testing.T) {
	next, err := tl.Build(append(schema.Builtin().Declarations(), tl.Declaration{Name: "test.futureMethod", Constructor: 0x11223340, Result: "Bool", Function: true}))
	if err != nil {
		t.Fatal(err)
	}
	first := &objectSessionFake{failure: errors.New("connection interrupted")}
	second := &objectSessionFake{}
	dials := 0
	x, err := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) {
		dials++
		if dials == 1 {
			return first, nil
		}
		return second, nil
	}, nil, RetryPolicy{MaxAttempts: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()
	if err = x.SetSchema(next, 237); err != nil {
		t.Fatal(err)
	}
	if _, err = x.BuildObject("test.futureMethod", nil); err != nil {
		t.Fatal(err)
	}
	result, err := x.InvokeObject(context.Background(), "test.futureMethod", nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Object().Plan().Name != "boolTrue" || dials != 2 || first.closed != 1 || second.schema != next || second.layer != 237 {
		t.Fatal("object reconnect lost accepted schema")
	}
}

func TestManagedObjectRejectsUnsupportedSessionWithoutRetry(t *testing.T) {
	dials := 0
	x, err := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) { dials++; return &fakeSession{}, nil }, nil, RetryPolicy{MaxAttempts: 3})
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()
	_, err = x.InvokeObject(context.Background(), "help.getConfig", nil)
	if !errors.Is(err, ErrObjectSession) || dials != 1 {
		t.Fatalf("err=%v dials=%d", err, dials)
	}
}

func TestManagedTransportStatusDoesNotReconnect(t *testing.T) {
	for _, code := range []int32{-404, -429, -444} {
		dials := 0
		x, err := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) {
			dials++
			return &objectSessionFake{failure: &TransportError{Code: code}}, nil
		}, nil, RetryPolicy{MaxAttempts: 3})
		if err != nil {
			t.Fatal(err)
		}
		_, err = x.InvokeObject(context.Background(), "help.getConfig", nil)
		_ = x.Close()
		var status *TransportError
		if !errors.As(err, &status) || status.Code != code || dials != 1 {
			t.Fatalf("transport status triggered reconnects: %v dials=%d", err, dials)
		}
	}
}

func TestManagedUnknownObjectMethodDoesNotReconnect(t *testing.T) {
	server, initial, cfg := startFakeClient(t, nil)
	_ = initial.Close()
	dials := 0
	x, err := NewManaged(cfg, func(ctx context.Context, cfg Config) (RPCSession, error) {
		dials++
		return Dial(ctx, cfg)
	}, nil, RetryPolicy{MaxAttempts: 3})
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()
	for _, name := range []string{"test.absentMethod", "boolTrue", ""} {
		if _, err := x.InvokeObject(context.Background(), name, nil); !errors.Is(err, ErrParam) {
			t.Fatalf("invalid method %q was not a parameter error: %v", name, err)
		}
	}
	if dials != 1 || server.Requests.Load() != 0 {
		t.Fatalf("invalid methods caused network work: dials=%d RPCs=%d", dials, server.Requests.Load())
	}
}

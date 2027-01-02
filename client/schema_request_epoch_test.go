package client

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/views"
)

func TestCompiledRequestHonorsReplacedSchemaBeforeTransmission(t *testing.T) {
	var sent atomic.Int32
	srv, x, _ := startFakeClient(t, func(q tl.Dynamic) ([]byte, error) {
		if q.Name == "help.getNearestDc" {
			sent.Add(1)
		}
		return bootstrap.FakeDefaultResult(q.Name)
	})
	old := x.ActiveSnapshot()
	q, err := old.Registry.Build("help.getNearestDc", nil)
	if err != nil {
		t.Fatal(err)
	}
	declarations := old.Schema.Declarations()
	out := declarations[:0]
	for _, d := range declarations {
		if d.Name != q.Plan().Name {
			out = append(out, d)
		}
	}
	next, err := tl.Build(out)
	if err != nil {
		t.Fatal(err)
	}
	if err = x.SetSchema(next, old.Layer+1); err != nil {
		t.Fatal(err)
	}
	srv.SetSchema(next)
	initial := srv.Requests.Load()
	if _, err = x.CallObject(t.Context(), q); !errors.Is(err, ErrParam) {
		t.Fatalf("obsolete method: %v", err)
	}
	if srv.Requests.Load() != initial || sent.Load() != 0 {
		t.Fatal("obsolete method reached the wire")
	}
	keep, err := views.HelpGetConfig(old.Registry)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = x.CallObject(t.Context(), keep); err != nil {
		t.Fatal("unchanged declarations must still work", err)
	}
}

func TestManagedCustomSessionHonorsExplicitSchemaBeforeTransmission(t *testing.T) {
	reg, err := tlpack.Compile([]tl.Declaration{{Name: "test.unchosen", Constructor: 0x812a2036, Function: true, Result: "long"}})
	if err != nil {
		t.Fatal(err)
	}
	obsolete, err := reg.Build("test.unchosen", nil)
	if err != nil {
		t.Fatal(err)
	}
	var sent atomic.Int32
	adapter := &objectSessionFake{fakeSession: fakeSession{call: func(context.Context, tl.Dynamic) (tl.Dynamic, error) { sent.Add(1); return tl.Dynamic{}, nil }}}
	m, err := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) { return adapter, nil }, nil, RetryPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if err = m.SetSchema(schema.Builtin(), schema.BuiltinLayer()); err != nil {
		t.Fatal(err)
	}
	if _, err = m.CallObject(t.Context(), obsolete); !errors.Is(err, ErrParam) || sent.Load() != 0 {
		t.Fatalf("unregistered method sent: %v", err)
	}
}

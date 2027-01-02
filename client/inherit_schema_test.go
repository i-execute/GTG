package client

import (
	"context"
	"errors"
	"testing"

	"github.com/i-execute/GTG/schema"
)

func TestInheritSchemaOnlyChangesDestinationWhenNeeded(t *testing.T) {
	a, b := new(Client), new(Client)
	layer := schema.BuiltinLayer() + 1
	if e := a.SetSchema(schema.Builtin(), layer); e != nil {
		t.Fatal(e)
	}
	if e := b.InheritSchema(t.Context(), a); e != nil {
		t.Fatal(e)
	}
	got := b.ActiveSnapshot()
	if got.Schema != a.ActiveSchema() || got.Registry != a.ActiveRegistry() || got.Layer != layer || got.Epoch != 1 {
		t.Fatal("tuple not inherited", got.Layer, got.Epoch)
	}
	if e := b.InheritSchema(t.Context(), a); e != nil || b.ActiveSnapshot().Epoch != got.Epoch {
		t.Fatal(e, "reinstalled unchanged schema")
	}
	if e := a.SetSchema(schema.Builtin(), layer+1); e != nil {
		t.Fatal(e)
	}
	if b.ActiveLayer() != layer {
		t.Fatal("independent snapshot mutated")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if e := b.InheritSchema(ctx, a); !errors.Is(e, context.Canceled) || b.ActiveLayer() != layer {
		t.Fatal(e)
	}
	if e := b.InheritSchema(t.Context(), a); e != nil || b.ActiveLayer() != layer+1 {
		t.Fatal(e)
	}
}

package client

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/goleak"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

type refreshTarget struct {
	applied atomic.Int64
	layer   atomic.Int64
}

func (t *refreshTarget) SetSchema(value *tl.Schema, layer int) error {
	t.applied.Add(1)
	t.layer.Store(int64(layer))
	return nil
}

func (t *refreshTarget) SyncSchema(ctx context.Context, options schema.ResolveOptions) (*schema.Accepted, error) {
	t.applied.Add(1)
	return nil, nil
}

func TestSchemaRefreshOnceUsesLoader(t *testing.T) {
	loader, err := schema.NewLoader(schema.LoaderOptions{Mode: schema.ModePinned})
	if err != nil {
		t.Fatal(err)
	}
	target := &refreshTarget{}
	once := schemaRefreshOnce(Config{SchemaLoader: loader}, target)
	if err := once(context.Background()); err != nil {
		t.Fatal(err)
	}
	if target.applied.Load() != 1 {
		t.Fatalf("applied = %d", target.applied.Load())
	}
	if target.layer.Load() != int64(schema.BuiltinLayer()) {
		t.Fatalf("layer = %d", target.layer.Load())
	}
}

func TestSchemaRefreshOnceUsesSyncSchema(t *testing.T) {
	target := &refreshTarget{}
	options := schema.ResolveOptions{Mode: schema.ModePinned}
	once := schemaRefreshOnce(Config{Schema: &options}, target)
	if err := once(context.Background()); err != nil {
		t.Fatal(err)
	}
	if target.applied.Load() != 1 {
		t.Fatalf("applied = %d", target.applied.Load())
	}
}

func TestStartSchemaRefreshDisabledAndCancelled(t *testing.T) {
	t.Cleanup(func() { goleak.VerifyNone(t, goleak.IgnoreCurrent()) })
	target := &refreshTarget{}
	t.Setenv("GTG_SCHEMA_REFRESH_DISABLE", "1")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	startSchemaRefresh(ctx, Config{}, target)
	time.Sleep(20 * time.Millisecond)
	if target.applied.Load() != 0 {
		t.Fatal("disabled refresh fired")
	}
	t.Setenv("GTG_SCHEMA_REFRESH_DISABLE", "")
	t.Setenv("GTG_SCHEMA_REFRESH_MTPROTO_CRON", "* * * * *")
	loader, err := schema.NewLoader(schema.LoaderOptions{Mode: schema.ModePinned})
	if err != nil {
		t.Fatal(err)
	}
	config := Config{SchemaLoader: loader}
	startSchemaRefresh(ctx, config, target)
	time.Sleep(20 * time.Millisecond)
	cancel()
	time.Sleep(20 * time.Millisecond)
	config.skipSchemaRefresh = true
	startSchemaRefresh(context.Background(), config, target)
}

func TestSchemaRefreshOnceDefaultPathOffline(t *testing.T) {
	target := &refreshTarget{}
	once := schemaRefreshOnce(Config{}, target)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := once(ctx); err == nil {
		t.Fatalf("default fetch unexpectedly succeeded: applied=%d", target.applied.Load())
	}
}

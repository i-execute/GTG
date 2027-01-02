package client

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/i-execute/GTG/internal/sched"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

const EnvRefreshMTProtoCron = "GTG_SCHEMA_REFRESH_MTPROTO_CRON"

type schemaSyncTarget interface {
	SetSchema(*tl.Schema, int) error
	applyResolved(context.Context, *schema.Accepted, bool) (*schema.Accepted, error)
	SyncSchema(context.Context, schema.ResolveOptions) (*schema.Accepted, error)
}

// Scheduled clients share the default cache. Serialize a refresh batch and
// reuse only the loader's accepted revision, never a client's private schema.
var scheduled struct {
	operationMutex
	dir    string
	loader *schema.Loader
	last   time.Time
}

func refreshDefault(ctx context.Context, target schemaSyncTarget) error {
	if err := scheduled.LockContext(ctx); err != nil {
		return err
	}
	defer scheduled.Unlock()
	dir, err := os.UserCacheDir()
	if err != nil || !filepath.IsAbs(dir) {
		// Avoid sharing a predictable cache in a world-writable temp directory.
		return nil
	}
	if scheduled.loader == nil || scheduled.dir != dir {
		store, err := schema.NewTDLib(schema.TDLibOptions{Dir: filepath.Join(dir, "gtg", "schema")})
		if err != nil {
			return err
		}
		loader, err := schema.NewLoader(schema.LoaderOptions{Mode: schema.ModeTrack, Store: store})
		if err != nil {
			return err
		}
		scheduled.dir, scheduled.loader, scheduled.last = dir, loader, time.Time{}
	}
	if time.Since(scheduled.last) < time.Minute {
		_, err := target.applyResolved(ctx, scheduled.loader.Current(), false)
		return err
	}
	active, err := scheduled.loader.Apply(ctx, target)
	if err == nil && active.Registry == scheduled.loader.Current().Registry {
		scheduled.last = time.Now()
	}
	return err
}

func schemaRefreshOnce(config Config, target schemaSyncTarget) func(context.Context) error {
	return func(ctx context.Context) error {
		if config.SchemaLoader != nil {
			_, err := config.SchemaLoader.Apply(ctx, target)
			return err
		}
		if config.Schema != nil {
			_, err := target.SyncSchema(ctx, *config.Schema)
			return err
		}
		return refreshDefault(ctx, target)
	}
}

func startSchemaRefresh(ctx context.Context, config Config, target schemaSyncTarget) {
	if config.skipSchemaRefresh {
		return
	}
	sched.StartAuto(ctx, EnvRefreshMTProtoCron, schemaRefreshOnce(config, target))
}

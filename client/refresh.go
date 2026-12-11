package client

import (
	"context"

	"github.com/i-execute/GTG/internal/sched"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

const EnvRefreshMTProtoCron = "GTG_SCHEMA_REFRESH_MTPROTO_CRON"

type schemaSyncTarget interface {
	SetSchema(*tl.Schema, int) error
	SyncSchema(context.Context, schema.ResolveOptions) (*schema.Accepted, error)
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
		store, err := schema.NewDesktop(schema.DesktopOptions{})
		if err != nil {
			return err
		}
		loader, err := schema.NewLoader(schema.LoaderOptions{Mode: schema.ModeTrack, Store: store})
		if err != nil {
			return err
		}
		_, err = loader.Apply(ctx, target)
		return err
	}
}

func startSchemaRefresh(ctx context.Context, config Config, target schemaSyncTarget) {
	if config.skipSchemaRefresh {
		return
	}
	sched.StartAuto(ctx, EnvRefreshMTProtoCron, schemaRefreshOnce(config, target))
}

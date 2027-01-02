package runtime

import (
	"context"
	"errors"
	"time"

	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/updates"
)

type dynamicUpdateStream interface {
	UpdateStreamEnabled() bool
	NextDynamicUpdate(context.Context) (tl.Dynamic, error)
}

func runPush(ctx context.Context, source dynamicUpdateStream, engine *updates.Engine, idle time.Duration) error {
	if err := engine.CatchUp(ctx); err != nil {
		return err
	}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		poll, stop := context.WithTimeout(ctx, idle)
		var value tl.Dynamic
		var active *tl.Schema
		var err error
		sourced, hasOrigin := source.(interface {
			NextDynamicUpdateWithSchema(context.Context) (tl.Dynamic, *tl.Schema, error)
		})
		if hasOrigin {
			value, active, err = sourced.NextDynamicUpdateWithSchema(poll)
		} else {
			value, err = source.NextDynamicUpdate(poll)
		}
		idleExpired := errors.Is(poll.Err(), context.DeadlineExceeded)
		stop()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			if !idleExpired || !errors.Is(err, context.DeadlineExceeded) {
				return err
			}
			if err := engine.Recover(ctx); err != nil {
				return err
			}
			continue
		}
		if hasOrigin {
			err = engine.ApplyWithSchema(ctx, value, active)
		} else {
			err = engine.Apply(ctx, value)
		}
		if err != nil {
			return err
		}
	}
}

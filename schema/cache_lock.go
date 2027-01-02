package schema

import (
	"context"
	"time"
)

func retryCacheLock(ctx context.Context, attempt func() (bool, error)) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		busy, err := attempt()
		if err != nil || !busy {
			return err
		}
		timer := time.NewTimer(10 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

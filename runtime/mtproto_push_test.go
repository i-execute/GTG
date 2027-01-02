package runtime

import (
	"context"
	"errors"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/updates"
	"testing"
	"time"
)

type pushTestSource struct {
	next func(context.Context) (tl.Dynamic, error)
}

func (s pushTestSource) UpdateStreamEnabled() bool                               { return true }
func (s pushTestSource) NextDynamicUpdate(c context.Context) (tl.Dynamic, error) { return s.next(c) }
func TestIdlePushRecoversOnlyAfterTimeoutAndSurfacesNonTimeoutError(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	state, _ := updates.New(updates.Snapshot{PTS: 3})
	n := 0
	e, _ := updates.NewEngine(state, func(c context.Context, from updates.Snapshot) (updates.Difference, error) {
		n++
		return updates.Difference{State: from, Final: true}, nil
	}, nil)
	expected := errors.New("underlying stream disconnected")
	calls := 0
	source := pushTestSource{func(c context.Context) (tl.Dynamic, error) {
		calls++
		if calls == 1 {
			<-c.Done()
			return tl.Dynamic{}, c.Err()
		}
		return tl.Dynamic{}, expected
	}}
	if err := runPush(ctx, source, e, time.Millisecond); !errors.Is(err, expected) || n != 2 || calls != 2 {
		t.Fatalf("return=%v recoveries=%d calls=%d", err, n, calls)
	}
}

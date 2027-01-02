package turbo

import (
	"context"
	"errors"
	"testing"
	"time"
)

type failLane struct{ f func() error }

func (l failLane) SavePart(context.Context, int64, int32, []byte) error           { return l.f() }
func (l failLane) ReadPart(context.Context, []byte, int64, int32) ([]byte, error) { return nil, l.f() }
func (l failLane) Close() error                                                   { return nil }

type failDialer struct{ lane FileClient }

func (d failDialer) DialFileDC(context.Context, int32) (FileClient, error) { return d.lane, nil }

func TestFloodBudgetAppliesToEveryRetry(t *testing.T) {
	for _, tc := range []struct {
		name  string
		err   error
		calls int
		max   time.Duration
	}{
		{"persistent", FloodError{Wait: time.Microsecond}, 3, time.Millisecond},
		{"pointer", &FloodError{Wait: time.Hour}, 1, time.Millisecond},
		{"zero", FloodError{}, 1, time.Millisecond},
		{"disabled", FloodError{Wait: time.Millisecond}, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			trip := errors.New("unexpected extra call")
			lane := failLane{f: func() error {
				calls++
				if calls > tc.calls {
					return trip
				}
				return tc.err
			}}
			_, err := Upload(t.Context(), failDialer{lane}, UploadTarget{DC: 2, Data: payload(4096)}, Options{Lanes: 1, PartSize: 4096, MaxRetries: 2, MaxFlood: tc.max})
			if calls != tc.calls || !errors.Is(err, ErrFloodWait) || !errors.Is(err, tc.err) {
				t.Fatalf("calls=%d err=%v", calls, err)
			}
		})
	}
}

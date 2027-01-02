package bootstrap

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestOutboundQueuePressureIsLocal(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	s := &Stream{done: make(chan struct{}), writes: make(chan *streamWrite, 1)}
	accepted, e := s.enqueue([]byte{1, 2, 3, 4}, true, true)
	if e != nil {
		t.Fatal(e)
	}
	s.finishWaiter(accepted)
	if _, _, e = s.Exchange(ctx, []byte{2, 3, 4, 5}); !errors.Is(e, ErrRPCBackpressure) {
		t.Fatal(e)
	}
	if s.terminal() != nil || s.inflight != 0 {
		t.Fatal("closed healthy stream or lost slot")
	}
	releaseBytes((<-s.writes).body)
	next, e := s.enqueue([]byte{2, 3, 4, 5}, true, true)
	if e != nil {
		t.Fatal(e)
	}
	s.finishWaiter(next)
	releaseBytes((<-s.writes).body)
}

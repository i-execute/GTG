package bootstrap

import (
	"bytes"
	"errors"
	"testing"
)

func TestClosedStreamReleasesEntirePendingBatch(t *testing.T) {
	stream := &Stream{err: ErrStreamClosed}
	bodies := make([][]byte, 3)
	reqs := make([]*streamWrite, len(bodies))
	for i := range bodies {
		bodies[i] = borrowBytes(8)
		copy(bodies[i], "example!")
		reqs[i] = &streamWrite{body: bodies[i]}
	}
	if err := stream.writeBatch(reqs); !errors.Is(err, ErrStreamClosed) {
		t.Fatal(err)
	}
	for i, req := range reqs {
		if req.body != nil || !bytes.Equal(bodies[i], make([]byte, len(bodies[i]))) {
			t.Fatalf("queued request %d retained its payload after close", i)
		}
	}
}

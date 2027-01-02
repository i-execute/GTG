package client

import (
	"bytes"
	"context"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
	"sync/atomic"
	"testing"
	"testing/synctest"
)

type budgetTestReader struct {
	r       *bytes.Reader
	fetched atomic.Int64
}

func (r *budgetTestReader) Read(p []byte) (int, error) {
	n, err := r.r.Read(p)
	r.fetched.Add(int64(n))
	return n, err
}

type budgetTestSession struct {
	fakeSession
	gate <-chan struct{}
	ack  *tlpack.Object
}

func (x *budgetTestSession) SetSchema(*tl.Schema, int) error { return nil }
func (x *budgetTestSession) CallObject(ctx context.Context, obj *tlpack.Object) (*ObjectResult, error) {
	select {
	case <-x.gate:
		return &ObjectResult{object: x.ack}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestUploadBufferBudgetIncludesWorkersAndReader(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const part = 4096
		gate := make(chan struct{})
		plan, _ := builtinSnapshot().Registry.PlanByName("boolTrue")
		dial := func(context.Context, Config) (RPCSession, error) {
			return &budgetTestSession{gate: gate, ack: tlpack.NewObject(plan)}, nil
		}
		primary, err := NewManaged(managedConfig(), dial, nil, RetryPolicy{})
		if err != nil {
			t.Fatal(err)
		}
		defer primary.Close()
		payload := make([]byte, part*16)
		source := &budgetTestReader{r: bytes.NewReader(payload)}
		done := make(chan error, 1)
		go func() {
			_, err := TurboUpload(context.Background(), primary, "budget.bin", source, int64(len(payload)), TransferOptions{PartSize: part, ConnectionsPerDC: 4, MaxBufferedBytes: 2 * part, Dialer: dial})
			done <- err
		}()
		synctest.Wait()
		outstanding := source.fetched.Load()
		close(gate)
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if outstanding != 2*part {
			t.Fatalf("unacknowledged bytes before releasing workers: %d; budget=%d", outstanding, 2*part)
		}
	})
}

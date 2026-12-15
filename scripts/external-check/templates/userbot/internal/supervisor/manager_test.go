package supervisor_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG-MTProto-template/internal/observability"
	"github.com/i-execute/GTG-MTProto-template/internal/supervisor"
)

type fakeRunner struct {
	id         string
	quarantine bool
	sink       chan<- *supervisor.Envelope
	mu         sync.RWMutex
	status     supervisor.AccountStatus
	lastErr    string
}

func (f *fakeRunner) AccountID() string { return f.id }

func (f *fakeRunner) Snapshot() supervisor.AccountSnapshot {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return supervisor.AccountSnapshot{ID: f.id, Status: f.status, LastError: f.lastErr}
}

func (f *fakeRunner) Run(ctx context.Context) {
	if f.quarantine {
		f.mu.Lock()
		f.status = supervisor.StatusQuarantined
		f.lastErr = errors.New("RPC 406 AUTH_KEY_DUPLICATED").Error()
		f.mu.Unlock()
		return
	}
	f.mu.Lock()
	f.status = supervisor.StatusOnline
	f.mu.Unlock()

	for i := 0; i < 3; i++ {
		select {
		case f.sink <- &supervisor.Envelope{AccountID: f.id, Kind: supervisor.KindMessage, UserID: int64(i + 1), Text: ".ping"}:
		case <-ctx.Done():
			return
		}
	}
	<-ctx.Done()
	f.mu.Lock()
	f.status = supervisor.StatusStopped
	f.mu.Unlock()
}

func TestMultiAccountPoolIsolatesQuarantineAndFanIn(t *testing.T) {
	var seen atomic.Int32
	seenByAcc := sync.Map{}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mgr := supervisor.NewManager(64, 4,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		observability.NewMetrics("test_ub"),
		func(_ context.Context, env *supervisor.Envelope) error {
			val, _ := seenByAcc.LoadOrStore(env.AccountID, new(atomic.Int32))
			val.(*atomic.Int32).Add(1)
			if seen.Add(1) == 6 {
				cancel()
			}
			return nil
		},
	)

	mgr.RegisterRunner(&fakeRunner{id: "acc-1", sink: mgr.Queue()})
	mgr.RegisterRunner(&fakeRunner{id: "acc-2", quarantine: true, sink: mgr.Queue()})
	mgr.RegisterRunner(&fakeRunner{id: "acc-3", sink: mgr.Queue()})

	done := make(chan error, 1)
	go func() { done <- mgr.Run(ctx) }()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("manager did not finish within timeout")
	}

	if seen.Load() != 6 {
		t.Fatalf("want 6 total events from acc-1 and acc-3, got %d", seen.Load())
	}
	snaps := mgr.Snapshots()
	if len(snaps) != 3 {
		t.Fatalf("want 3 snapshots, got %d", len(snaps))
	}
	if snaps[1].ID != "acc-2" || snaps[1].Status != supervisor.StatusQuarantined {
		t.Fatalf("expected acc-2 quarantined, got %+v", snaps[1])
	}
}

package client

import (
	"bytes"
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/views"
)

type blockedDownloadWriter struct {
	started         chan struct{}
	regular, closed atomic.Bool
}

func (w *blockedDownloadWriter) WriteAt(p []byte, off int64) (int, error) {
	w.regular.Store(true)
	return 0, errors.New("expected context-aware destination")
}
func (w *blockedDownloadWriter) WriteAtContext(ctx context.Context, p []byte, off int64) (int, error) {
	select {
	case w.started <- struct{}{}:
	default:
	}
	<-ctx.Done()
	return 0, ctx.Err()
}
func (w *blockedDownloadWriter) Close() error { w.closed.Store(true); return nil }
func TestTurboDownloadCancelsContextAwareWriterWithoutClosing(t *testing.T) {
	for _, test := range []struct {
		name        string
		size        int64
		target      int
		closeClient bool
	}{{"probe", 3, 0, false}, {"first_chunk", 4099, 0, true}, {"worker", 3, 2, false}} {
		t.Run(test.name, func(t *testing.T) {
			_, origin := startFakeManaged(t, func(q tl.Dynamic) ([]byte, error) {
				if q.Name != "upload.getFile" {
					return bootstrap.FakeDefaultResult(q.Name)
				}
				n := min(int64(4096), test.size-q.Fields["offset"].(int64))
				return schema.Builtin().Encode(tl.Dynamic{Name: "upload.file", Fields: map[string]any{"type": tl.Dynamic{Name: "storage.filePartial"}, "mtime": int32(1), "bytes": bytes.Repeat([]byte{25}, int(n))}})
			}, nil)
			origin.configMu.Lock()
			origin.config.DC = 2
			origin.configMu.Unlock()
			loc, e := views.InputDocumentFileLocation(origin.ActiveRegistry(), 1, 2, nil, "")
			if e != nil {
				t.Fatal(e)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			sink := &blockedDownloadWriter{started: make(chan struct{}, 1)}
			done := make(chan error, 1)
			go func() {
				_, e := TurboDownload(ctx, origin, loc, test.size, sink, TransferOptions{PartSize: 4096, TargetDC: test.target, ConnectionsPerDC: 1})
				done <- e
			}()
			select {
			case <-sink.started:
			case e := <-done:
				t.Fatalf("before write: %v", e)
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			if test.closeClient {
				origin.Close()
			} else {
				cancel()
			}
			select {
			case e := <-done:
				if !errors.Is(e, context.Canceled) {
					t.Fatal(e)
				}
			case <-time.After(time.Second):
				t.Fatal("destination stayed blocked")
			}
			if sink.regular.Load() || sink.closed.Load() {
				t.Fatal("touched unowned destination")
			}
		})
	}
}

func TestCDNDownloadDestinationPreservesContext(t *testing.T) {
	sink := &blockedDownloadWriter{started: make(chan struct{}, 1)}
	wrapped := &cdnDestination{WriterAt: sink, end: 45}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- writeDownloadPart(ctx, wrapped, []byte("already verified"), 80) }()
	select {
	case <-sink.started:
		cancel()
	case e := <-done:
		t.Fatalf("before write: %v", e)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if e := <-done; !errors.Is(e, context.Canceled) || sink.regular.Load() || wrapped.end != 45 {
		t.Fatal(e, sink.regular.Load(), wrapped.end)
	}
}

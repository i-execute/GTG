package client

import (
	"bytes"
	"context"
	"errors"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/views"
)

func TestTurboUploadRequiresPartAcknowledgement(t *testing.T) {
	var progress atomic.Int32
	_, primary := startFakeManaged(t, func(req tl.Dynamic) ([]byte, error) {
		if req.Name == "upload.saveFilePart" {
			return schema.Builtin().Encode(tl.Dynamic{Name: "boolFalse"})
		}
		return bootstrap.FakeDefaultResult(req.Name)
	}, nil)
	got, err := TurboUpload(context.Background(), primary, "example.bin", bytes.NewReader([]byte("abc")), 3, TransferOptions{PartSize: 4096, OnProgress: func(int64, int64) { progress.Add(1) }})
	if got != nil || !errors.Is(err, ErrTransfer) || progress.Load() != 0 {
		t.Fatalf("unacknowledged part: result=%v err=%v progress=%d", got != nil, err, progress.Load())
	}
}

type shortNilWriter struct{}

func (shortNilWriter) WriteAt(data []byte, _ int64) (int, error) { return len(data) - 1, nil }

func TestTurboDownloadValidatesReturnedBytes(t *testing.T) {
	for _, tc := range []struct {
		name            string
		size, wantBytes int64
		writer          io.WriterAt
		wantErr         error
	}{
		{"short_probe", 7, 3, &sliceWriterAt{}, io.ErrUnexpectedEOF},
		{"oversize_probe", 3, 7, &sliceWriterAt{}, ErrTransfer},
		{"short_second", 4099, 4098, &sliceWriterAt{}, io.ErrUnexpectedEOF},
		{"short_write", 0, 3, shortNilWriter{}, io.ErrShortWrite},
		{"short_write_after_probe", 5000, 5000, &shortSecondWriter{}, io.ErrShortWrite},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, primary := startFakeManaged(t, func(req tl.Dynamic) ([]byte, error) {
				if req.Name == "upload.getFile" {
					offset := req.Fields["offset"].(int64)
					limit := int64(req.Fields["limit"].(int32))
					n := min(limit, max(int64(0), tc.wantBytes-offset))
					return schema.Builtin().Encode(tl.Dynamic{Name: "upload.file", Fields: map[string]any{"type": tl.Dynamic{Name: "storage.filePartial"}, "mtime": int32(1), "bytes": make([]byte, n)}})
				}
				return bootstrap.FakeDefaultResult(req.Name)
			}, nil)
			loc, err := views.InputDocumentFileLocation(primary.ActiveRegistry(), 1, 2, nil, "")
			if err != nil {
				t.Fatal(err)
			}
			got, err := TurboDownload(context.Background(), primary, loc, tc.size, tc.writer, TransferOptions{ConnectionsPerDC: 1, PartSize: 4096})
			if got != nil || !errors.Is(err, tc.wantErr) {
				t.Fatalf("result=%v err=%v expected %v", got, err, tc.wantErr)
			}
		})
	}
}

type shortSecondWriter struct{}

func (*shortSecondWriter) WriteAt(p []byte, off int64) (int, error) {
	if off == 0 {
		return len(p), nil
	}
	return len(p) - 1, nil
}

func TestDownloadWriterReassemblesSparseOrder(t *testing.T) {
	var dst sliceWriterAt
	for _, v := range []struct {
		off  int64
		part string
	}{{5, "world"}, {0, "hello"}, {10, "!"}} {
		if _, err := dst.WriteAt([]byte(v.part), v.off); err != nil {
			t.Fatal(err)
		}
	}
	if string(dst.buf) != "helloworld!" {
		t.Fatalf("out-of-order reassembly: %q", dst.buf)
	}
	if n, err := dst.WriteAt(nil, 0); n != 0 || err != nil {
		t.Fatal(n, err)
	}
	if _, err := dst.WriteAt([]byte{1}, -1); !errors.Is(err, ErrTransfer) {
		t.Fatal("negative offset")
	}
}

func TestTurboUploadProgressIsSerialized(t *testing.T) {
	_, primary := startFakeManaged(t, func(req tl.Dynamic) ([]byte, error) {
		if req.Name == "upload.saveFilePart" {
			return schema.Builtin().Encode(tl.Dynamic{Name: "boolTrue"})
		}
		return bootstrap.FakeDefaultResult(req.Name)
	}, nil)
	payload := make([]byte, 24*4096)
	var active atomic.Int32
	var overlap atomic.Bool
	var last atomic.Int64
	_, err := TurboUpload(context.Background(), primary, "parallel.bin", bytes.NewReader(payload), int64(len(payload)), TransferOptions{
		ConnectionsPerDC: 4, PartSize: 4096, OnProgress: func(done, total int64) {
			if active.Add(1) != 1 {
				overlap.Store(true)
			}
			if old := last.Swap(done); done <= old || done > total {
				overlap.Store(true)
			}
			time.Sleep(time.Millisecond)
			active.Add(-1)
		}})
	if err != nil || overlap.Load() || last.Load() != int64(len(payload)) {
		t.Fatalf("err=%v overlap=%v done=%d", err, overlap.Load(), last.Load())
	}
}

func TestClosingPrimaryCancelsTransfer(t *testing.T) {
	var count atomic.Int32
	_, primary := startFakeManaged(t, func(req tl.Dynamic) ([]byte, error) {
		if req.Name == "upload.getFile" {
			count.Add(1)
			return schema.Builtin().Encode(tl.Dynamic{Name: "upload.file", Fields: map[string]any{"type": tl.Dynamic{Name: "storage.filePartial"}, "mtime": int32(1), "bytes": make([]byte, 4096)}})
		}
		return bootstrap.FakeDefaultResult(req.Name)
	}, nil)
	location, err := views.InputDocumentFileLocation(primary.ActiveRegistry(), 1, 2, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	opts := TransferOptions{PartSize: 4096, ConnectionsPerDC: 1, OnProgress: func(done, _ int64) {
		if done == 4096 {
			_ = primary.Close()
		}
	}}
	got, err := TurboDownload(context.Background(), primary, location, 3*4096, &sliceWriterAt{}, opts)
	if !errors.Is(err, context.Canceled) || got != nil || count.Load() != 1 {
		t.Fatalf("primary closed: result=%v err=%v requests=%d", got, err, count.Load())
	}
}

package client

import (
	"bytes"
	"errors"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/views"
	"sync/atomic"
	"testing"
)

func TestDownloadResultBudget(t *testing.T) {
	data := bytes.Repeat([]byte{7}, 4105)
	for _, tc := range []struct {
		name        string
		size, limit int64
		wantErr     bool
		noRPC       bool
	}{
		{"exact", 4105, 4105, false, false}, {"positive_over", 4105, 4104, true, true}, {"negative_limit", 4105, -1, true, true}, {"unknown_exact", -1, 4105, false, false}, {"unknown_over", -1, 4104, true, false}, {"default", -1, 0, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			_, m := startFakeManaged(t, func(q tl.Dynamic) ([]byte, error) {
				if q.Name != "upload.getFile" {
					return bootstrap.FakeDefaultResult(q.Name)
				}
				requests.Add(1)
				off := q.Fields["offset"].(int64)
				n := int64(q.Fields["limit"].(int32))
				begin := min(off, int64(len(data)))
				end := min(off+n, int64(len(data)))
				return schema.Builtin().Encode(tl.Dynamic{Name: "upload.file", Fields: map[string]any{"type": tl.Dynamic{Name: "storage.filePartial"}, "mtime": int32(1), "bytes": data[begin:end]}})
			}, nil)
			loc, e := views.InputDocumentFileLocation(m.ActiveRegistry(), 1, 2, nil, "")
			if e != nil {
				t.Fatal(e)
			}
			got, res, err := TurboDownloadBytes(t.Context(), m, loc, tc.size, TransferOptions{PartSize: 4096, ConnectionsPerDC: 1, MaxResultBytes: tc.limit})
			if tc.wantErr {
				if !errors.Is(err, ErrTransfer) || res != nil || got != nil {
					t.Fatalf("expected rejection got %v,%d,%v", res, len(got), err)
				}
			} else if err != nil || !bytes.Equal(got, data) || res.Size != int64(len(data)) {
				t.Fatalf("want full file: %v,%d,%v", res, len(got), err)
			}
			if tc.noRPC && requests.Load() != 0 {
				t.Fatal(requests.Load())
			}
		})
	}
}

func TestDownloadBudgetAlsoClampsGrowth(t *testing.T) {
	w := sliceWriterAt{limit: 5000}
	if _, e := w.WriteAt(make([]byte, 4096), 0); e != nil {
		t.Fatal(e)
	}
	if _, e := w.WriteAt(make([]byte, 904), 4096); e != nil {
		t.Fatal(e)
	}
	if cap(w.buf) > 5000 {
		t.Fatalf("capacity=%d", cap(w.buf))
	}
	if n, e := w.WriteAt([]byte{1}, 5000); n != 0 || !errors.Is(e, ErrTransfer) || len(w.buf) != 5000 {
		t.Fatalf("%d,%v,%d", n, e, len(w.buf))
	}
}

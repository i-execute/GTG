package client

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/views"
)

func TestUnknownOrdinaryDownloadConfirmsShortChunkAtAlignedOffset(t *testing.T) {
	for _, test := range []struct {
		name          string
		first         int
		contradiction bool
		target        int
	}{{"short_first", 31, false, 0}, {"short_after_full", 4096, false, 0}, {"short_first_contradiction", 31, true, 0}, {"short_after_full_contradiction", 4096, true, 0}, {"explicit_dc_no_probe", 31, false, 2}, {"explicit_dc_contradiction", 31, true, 2}} {
		t.Run(test.name, func(t *testing.T) {
			var requests, empty atomic.Int32
			srv, origin := startFakeManaged(t, func(q tl.Dynamic) ([]byte, error) {
				if q.Name != "upload.getFile" {
					return bootstrap.FakeDefaultResult(q.Name)
				}
				off := q.Fields["offset"].(int64)
				if off%4096 != 0 {
					t.Errorf("unaligned offset %d", off)
				}
				requests.Add(1)
				var n int
				switch {
				case off == 0:
					n = test.first
				case off == 4096 && test.first == 4096:
					n = 9
				case test.contradiction && off == 4096 && test.first < 4096:
					n = 2
				case test.contradiction && off == 8192 && test.first == 4096:
					n = 2
				}
				if n == 0 {
					empty.Add(1)
				}
				return schema.Builtin().Encode(tl.Dynamic{Name: "upload.file", Fields: map[string]any{"type": tl.Dynamic{Name: "storage.filePartial"}, "mtime": int32(1), "bytes": bytes.Repeat([]byte{0x41}, n)}})
			}, nil)
			_ = srv
			origin.configMu.Lock()
			origin.config.DC = 2
			origin.configMu.Unlock()
			loc, e := views.InputDocumentFileLocation(origin.ActiveRegistry(), 1, 2, nil, "")
			if e != nil {
				t.Fatal(e)
			}
			var data sliceWriterAt
			r, e := TurboDownload(t.Context(), origin, loc, -1, &data, TransferOptions{PartSize: 4096, TargetDC: test.target, ConnectionsPerDC: 1, InFlightPerConnection: 1})
			want := test.first
			if want == 4096 {
				want += 9
			}
			if test.contradiction {
				if r != nil || !errors.Is(e, ErrTransfer) || len(data.buf) != want {
					t.Fatal(r, e, len(data.buf))
				}
				return
			}
			if e != nil || r.Size != int64(want) || len(data.buf) != want || empty.Load() != 1 || requests.Load() < 2 {
				t.Fatal(r, e, len(data.buf), empty.Load(), requests.Load())
			}
			if test.target == 0 && test.first < 4096 && r.SHA256 != sha256.Sum256(data.buf) {
				t.Fatal("lost digest for single probe")
			}
		})
	}
}

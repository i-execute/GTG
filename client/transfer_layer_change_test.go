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

func TestActiveFileTransferFollowsCompatibleMethodRenumbering(t *testing.T) {
	for _, mode := range []string{"known", "stream", "download", "stale_location"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
			defer cancel()
			src := make([]byte, 4097)
			for i := range src {
				src[i] = byte(i)
			}
			base := schema.Builtin()
			ds := base.Declarations()
			ids := map[string]uint32{"upload.saveFilePart": 0x71335001, "upload.saveBigFilePart": 0x71335002, "inputFile": 0x71335003, "inputFileBig": 0x71335004, "upload.getFile": 0x71335005}
			if mode == "stale_location" {
				ids["inputDocumentFileLocation"] = 0x71335006
			}
			for i := range ds {
				if id, ok := ids[ds[i].Name]; ok {
					ds[i].Constructor = id
				}
			}
			next, e := tl.Build(ds)
			if e != nil {
				t.Fatal(e)
			}
			var remote atomic.Pointer[tl.Schema]
			remote.Store(base)
			var calls atomic.Int32
			server, m := startFakeManaged(t, func(q tl.Dynamic) ([]byte, error) {
				switch q.Name {
				case "upload.saveFilePart", "upload.saveBigFilePart":
					calls.Add(1)
					return remote.Load().Encode(tl.Dynamic{Name: "boolTrue"})
				case "upload.getFile":
					calls.Add(1)
					o := int(q.Fields["offset"].(int64))
					return remote.Load().Encode(tl.Dynamic{Name: "upload.file", Fields: map[string]any{"type": tl.Dynamic{Name: "storage.filePartial"}, "mtime": int32(1), "bytes": src[o:min(o+4096, len(src))]}})
				}
				return bootstrap.FakeDefaultResult(q.Name)
			}, nil)
			var switched atomic.Bool
			opts := TransferOptions{PartSize: 4096, ConnectionsPerDC: 1, InFlightPerConnection: 1, OnProgress: func(done, _ int64) {
				if done == 4096 && switched.CompareAndSwap(false, true) {
					if e := m.SetSchema(next, schema.BuiltinLayer()+1); e != nil {
						t.Error(e)
						return
					}
					remote.Store(next)
					server.SetSchema(next)
				}
			}}
			wantCalls := int32(2)
			if mode == "download" || mode == "stale_location" {
				loc, e := views.InputDocumentFileLocation(m.ActiveRegistry(), 1, 2, nil, "")
				if e != nil {
					t.Fatal(e)
				}
				got, _, e := TurboDownloadBytes(ctx, m, loc, int64(len(src)), opts)
				if mode == "stale_location" {
					if got != nil || !errors.Is(e, ErrParam) || calls.Load() != 1 {
						t.Fatalf("sent stale nested location: bytes=%d error=%v calls=%d", len(got), e, calls.Load())
					}
					loc, e = views.InputDocumentFileLocation(m.ActiveRegistry(), 1, 2, nil, "")
					if e != nil {
						t.Fatal(e)
					}
					got, _, e = TurboDownloadBytes(ctx, m, loc, int64(len(src)), opts)
					wantCalls = 3
				}
				if e != nil || !bytes.Equal(got, src) {
					t.Fatalf("downloaded %d bytes: %v", len(got), e)
				}
			} else {
				var result *UploadResult
				if mode == "known" {
					result, e = TurboUpload(ctx, m, "file.bin", bytes.NewReader(src), int64(len(src)), opts)
				} else {
					result, e = TurboUploadStream(ctx, m, "file.bin", bytes.NewReader(src), opts)
				}
				if e != nil || result == nil {
					t.Fatal("upload did not outlive compatible schema change", e)
				}
				if result.InputFile.Plan().Constructor != ids[result.InputFile.Plan().Name] {
					t.Fatalf("old result constructor %x", result.InputFile.Plan().Constructor)
				}
			}
			if !switched.Load() || calls.Load() != wantCalls {
				t.Fatal("did not use both layers", calls.Load(), wantCalls)
			}
		})
	}
}

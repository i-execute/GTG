package client

import (
	"bytes"
	"context"
	"crypto/sha256"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/views"
)

func TestManagedOneMiBDownloadFitsTransportEnvelope(t *testing.T) {
	src := make([]byte, (1<<20)+129)
	for i := range src {
		src[i] = byte(i*31 + 7)
	}
	var gets atomic.Int32
	_, primary := startFakeManaged(t, func(q tl.Dynamic) ([]byte, error) {
		if q.Name == "upload.getFile" {
			gets.Add(1)
			off := int(q.Fields["offset"].(int64))
			n := int(q.Fields["limit"].(int32))
			return schema.Builtin().Encode(tl.Dynamic{Name: "upload.file", Fields: map[string]any{"type": tl.Dynamic{Name: "storage.filePartial"}, "mtime": int32(1), "bytes": src[off:min(off+n, len(src))]}})
		}
		return bootstrap.FakeDefaultResult(q.Name)
	}, nil)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	loc, e := views.InputDocumentFileLocation(primary.ActiveRegistry(), 1, 2, nil, "")
	if e != nil {
		t.Fatal(e)
	}
	got, r, e := TurboDownloadBytes(ctx, primary, loc, int64(len(src)), TransferOptions{PartSize: 1 << 20, ConnectionsPerDC: 1, InFlightPerConnection: 1})
	if e != nil || !bytes.Equal(got, src) || r == nil || r.SHA256 != sha256.Sum256(src) || gets.Load() != 3 {
		t.Fatalf("bytes=%d gets=%d err=%v", len(got), gets.Load(), e)
	}
}

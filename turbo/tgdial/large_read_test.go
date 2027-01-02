package tgdial

import (
	"bytes"
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/tl"
)

func TestNativeOneMiBLogicalReadFitsTransportEnvelope(t *testing.T) {
	src := make([]byte, 1<<20)
	for i := range src {
		src[i] = byte(i*31 + 7)
	}
	ref, e := DocumentRef(1, 2, nil)
	if e != nil {
		t.Fatal(e)
	}
	var calls atomic.Int32
	l := fileHandler(t, func(q tl.Dynamic) ([]byte, error) {
		if q.Name == "upload.getFile" {
			calls.Add(1)
			off := int(q.Fields["offset"].(int64))
			n := int(q.Fields["limit"].(int32))
			return wireObject("upload.file", map[string]any{"type": tl.Dynamic{Name: "storage.filePartial"}, "mtime": int32(1), "bytes": src[off:min(off+n, len(src))]})
		}
		return bootstrap.FakeDefaultResult(q.Name)
	})
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	got, e := l.ReadPart(ctx, ref, 0, 1<<20)
	if e != nil || !bytes.Equal(got, src) || calls.Load() != 2 {
		t.Fatalf("bytes=%d gets=%d err=%v", len(got), calls.Load(), e)
	}
}

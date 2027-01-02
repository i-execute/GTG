package tgdial

import (
	"context"
	"errors"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/turbo"
	"sync"
	"testing"
)

type ownedWire struct{ *fileClient }

func (w ownedWire) Close() error                                                { return nil }
func (w ownedWire) DialFileDC(context.Context, int32) (turbo.FileClient, error) { return w, nil }

func TestUploadSelectsMethodPerFileOnOneDialer(t *testing.T) {
	const step = 512 << 10
	sizes := map[int64]int{1: step + 7, 2: 10 << 20, 3: (10 << 20) + 1, 4: 15}
	var mu sync.Mutex
	received := make(map[int64]int)
	calls := make(map[int64]int)
	var issue string
	lane := fileHandler(t, func(q tl.Dynamic) ([]byte, error) {
		if q.Name != "upload.saveFilePart" && q.Name != "upload.saveBigFilePart" {
			return bootstrap.FakeDefaultResult(q.Name)
		}
		id := q.Fields["file_id"].(int64)
		wanted := sizes[id]
		large := wanted > 10<<20
		mu.Lock()
		defer mu.Unlock()
		calls[id]++
		received[id] += len(q.Fields["bytes"].([]byte))
		if (q.Name == "upload.saveBigFilePart") != large {
			issue = "wrong method"
		}
		if large {
			n, ok := q.Fields["file_total_parts"].(int32)
			if !ok || n != int32((wanted+step-1)/step) {
				issue = "wrong file_total_parts"
			}
		}
		return schema.Builtin().Encode(tl.Dynamic{Name: "boolTrue"})
	})
	d := ownedWire{lane}
	for id := int64(1); id <= 4; id++ {
		out, e := turbo.Upload(t.Context(), d, turbo.UploadTarget{DC: 2, FileID: id, Data: make([]byte, sizes[id])}, turbo.Options{Lanes: 1, PartSize: step})
		if e != nil || out.Uploaded != int64(sizes[id]) {
			t.Fatal(out, e)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if issue != "" {
		t.Error(issue)
	}
	for id, n := range sizes {
		if received[id] != n || calls[id] != (n+step-1)/step {
			t.Errorf("%d: bytes=%d,calls=%d", id, received[id], calls[id])
		}
	}
}
func TestUploadRejectsInvalidPartPlanBeforeDial(t *testing.T) {
	lane := fileHandler(t, func(q tl.Dynamic) ([]byte, error) {
		if q.Name == "upload.saveFilePart" {
			t.Error("unexpected file part")
		}
		return bootstrap.FakeDefaultResult(q.Name)
	})
	for _, tc := range []struct {
		name string
		size int
		step int32
		want error
	}{{"empty", 0, 4096, turbo.ErrSize}, {"not_multiple", 5000, 3000, turbo.ErrLanes}, {"not_divisor", 10000, 3072, turbo.ErrLanes}} {
		t.Run(tc.name, func(t *testing.T) {
			_, e := turbo.Upload(t.Context(), ownedWire{lane}, turbo.UploadTarget{DC: 2, FileID: 7, Data: make([]byte, tc.size)}, turbo.Options{PartSize: tc.step})
			if !errors.Is(e, tc.want) {
				t.Fatalf("expected %v, got %v", tc.want, e)
			}
		})
	}
}

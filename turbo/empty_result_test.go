package turbo

import (
	"context"
	"crypto/sha256"
	"errors"
	"math"
	"testing"
)

func TestEmptyDownloadNeedsNoFileDial(t *testing.T) {
	d := phaseDial{func(context.Context, int32) (FileClient, error) { return nil, ErrLanes }}
	data, summary, e := Download(t.Context(), d, DownloadTarget{DC: 1, Size: 0}, Options{})
	if e != nil || data == nil || len(data) != 0 || summary.Lanes != 0 || summary.Parts != 0 || summary.SHA256 != sha256.Sum256(nil) {
		t.Fatalf("empty result=%v summary=%v err=%v", data, summary, e)
	}
	c, cancel := context.WithCancel(t.Context())
	cancel()
	_, _, e = Download(c, d, DownloadTarget{}, Options{})
	if !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
}
func TestBufferFileMaterializesOnlyItsStoredPrefix(t *testing.T) {
	for _, hint := range []int64{-1, math.MaxInt64, 1} {
		b := NewBufferFile(hint)
		if len(b.Bytes()) != 0 {
			t.Fatal("non-empty")
		}
		_ = b.save(1, []byte("b"))
		if len(b.Bytes()) != 0 {
			t.Fatal("hole")
		}
		_ = b.save(0, []byte("a"))
		out := b.Bytes()
		if string(out) != "ab" || cap(out) != 2 {
			t.Fatalf("materialized %s cap %d", out, cap(out))
		}
		out[0] = 'x'
		if string(b.Bytes()) != "ab" {
			t.Fatal("exposed saved buffer")
		}
	}
}

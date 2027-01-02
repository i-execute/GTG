package tgdial

import (
	"bytes"
	"errors"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/turbo"
	"math"
	"sync"
	"testing"
)

func TestLogicalReadsObeyTelegramWireWindows(t *testing.T) {
	const page = 1 << 20
	data := make([]byte, page+60)
	for i := range data {
		data[i] = byte((i * 59) % 197)
	}
	ref, e := DocumentRef(1, 2, nil)
	if e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		name string
		off  int64
		n    int32
	}{{"tail", page, 60}, {"interior", 1025, 4096}, {"cross_page", page - 17, 39}, {"short_file", page, 4096}, {"eof", page + 60, 4096}} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			requests := 0
			l := fileHandler(t, func(q tl.Dynamic) ([]byte, error) {
				if q.Name != "upload.getFile" {
					return bootstrap.FakeDefaultResult(q.Name)
				}
				off := q.Fields["offset"].(int64)
				n := int64(q.Fields["limit"].(int32))
				mu.Lock()
				requests++
				mu.Unlock()
				if n <= 0 || off < 0 || off%4096 != 0 || n%4096 != 0 || page%n != 0 || off/page != (off+n-1)/page {
					return schema.Builtin().Encode(tl.Dynamic{Name: "rpc_error", Fields: map[string]any{"error_code": int32(400), "error_message": "LIMIT_INVALID"}})
				}
				begin := min(off, int64(len(data)))
				end := min(off+n, int64(len(data)))
				return schema.Builtin().Encode(tl.Dynamic{Name: "upload.file", Fields: map[string]any{"type": tl.Dynamic{Name: "storage.filePartial"}, "mtime": int32(1), "bytes": data[begin:end]}})
			})
			got, err := l.ReadPart(t.Context(), ref, tc.off, tc.n)
			if err != nil || !bytes.Equal(got, data[tc.off:min(tc.off+int64(tc.n), int64(len(data)))]) {
				t.Fatalf("logical %d+%d got %d err %v", tc.off, tc.n, len(got), err)
			}
			mu.Lock()
			defer mu.Unlock()
			if tc.name == "cross_page" && requests != 2 {
				t.Fatalf("%d RPCs", requests)
			}
		})
	}
}

func TestReadPartValidatesLogicalRange(t *testing.T) {
	ref, e := DocumentRef(1, 2, nil)
	if e != nil {
		t.Fatal(e)
	}
	calls := 0
	l := fileHandler(t, func(q tl.Dynamic) ([]byte, error) {
		if q.Name == "upload.getFile" {
			calls++
			return schema.Builtin().Encode(tl.Dynamic{Name: "rpc_error", Fields: map[string]any{"error_code": int32(400), "error_message": "BAD_REQUEST"}})
		}
		return bootstrap.FakeDefaultResult(q.Name)
	})
	for _, r := range []struct {
		o int64
		n int32
	}{{-1, 4096}, {0, -1}, {0, 0}, {math.MaxInt64 - 1, 4096}, {0, 1048577}} {
		if _, e := l.ReadPart(t.Context(), ref, r.o, r.n); !errors.Is(e, turbo.ErrPart) {
			t.Fatalf("%+v => %v", r, e)
		}
	}
	if calls != 0 {
		t.Fatal(calls)
	}
}

package client

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"io"
	"sync"
	"testing"
)

type eofOnLast struct{ p []byte }

func (r *eofOnLast) Read(p []byte) (int, error) {
	n := copy(p, r.p)
	r.p = r.p[n:]
	if len(r.p) == 0 {
		return n, io.EOF
	}
	return n, nil
}
func TestStreamUploadWireContract(t *testing.T) {
	for _, tc := range []struct {
		name    string
		n, step int
		inline  bool
		want    []int32
		max     int
	}{{"below10M", 59, 4096, false, []int32{1}, 0}, {"tail", 4099, 4096, false, []int32{-1, 2}, 0}, {"exact_with_empty_final", 8192, 4096, false, []int32{-1, -1, 2}, 0}, {"exact_with_inline_eof", 8192, 4096, true, []int32{-1, 2}, 0}, {"exact_max", 8192, 4096, false, []int32{-1, 2}, 2}, {"above10M", (10 << 20) + 73, 512 << 10, false, nil, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			data := make([]byte, tc.n)
			for i := range data {
				data[i] = byte((31*i + 5) % 227)
			}
			var mu sync.Mutex
			var totals []int32
			var received, logical int
			var id int64
			var problem string
			_, m := startFakeManaged(t, func(q tl.Dynamic) ([]byte, error) {
				switch q.Name {
				case "upload.saveFilePart":
					mu.Lock()
					problem = "used small file RPC"
					mu.Unlock()
				case "upload.saveBigFilePart":
					mu.Lock()
					defer mu.Unlock()
					part := q.Fields["file_part"].(int32)
					total := q.Fields["file_total_parts"].(int32)
					p := q.Fields["bytes"].([]byte)
					fid := q.Fields["file_id"].(int64)
					if len(totals) == 0 {
						id = fid
					}
					if int(part) != len(totals) || id != fid || received+len(p) > len(data) || !bytes.Equal(p, data[received:received+len(p)]) {
						problem = "wrong file ID, order or payload"
					}
					if len(p) > 0 {
						logical++
					}
					received += len(p)
					totals = append(totals, total)
					return schema.Builtin().Encode(tl.Dynamic{Name: "boolTrue"})
				}
				return bootstrap.FakeDefaultResult(q.Name)
			}, nil)
			var source io.Reader = bytes.NewReader(data)
			if tc.inline {
				source = &eofOnLast{p: data}
			}
			var last int64
			out, err := TurboUploadStream(t.Context(), m, "video.bin", source, TransferOptions{PartSize: tc.step, MaxParts: tc.max, OnProgress: func(done, total int64) {
				if total != -1 || done <= last {
					t.Errorf("progress %d,%d", done, total)
				}
				last = done
			}})
			mu.Lock()
			defer mu.Unlock()
			if err != nil || out == nil || !out.Big || out.InputFile.Plan().Name != "inputFileBig" || int(out.Size) != tc.n || out.MD5Hex != "" || out.SHA256 != sha256.Sum256(data) || out.FileID != id || out.Parts != int32(logical) || received != tc.n || problem != "" {
				t.Fatalf("out=%v,err=%v,received=%d,issue=%s", out, err, received, problem)
			}
			expected := tc.want
			if expected == nil {
				expected = make([]int32, logical)
				for i := range expected {
					expected[i] = -1
				}
				expected[len(expected)-1] = int32(logical)
			}
			if len(totals) != len(expected) {
				t.Fatalf("totals %v expected %v", totals, expected)
			}
			for i := range totals {
				if totals[i] != expected[i] {
					t.Fatalf("totals %v expected %v", totals, expected)
				}
			}
		})
	}
}
func TestStreamUploadRejectsOverflowAndFalseAck(t *testing.T) {
	for _, tc := range []struct {
		name      string
		n         int
		yes       bool
		wantCalls int
	}{{"empty", 0, true, 0}, {"max", 4097, true, 0}, {"false_ack", 7, false, 1}} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			calls := 0
			_, m := startFakeManaged(t, func(q tl.Dynamic) ([]byte, error) {
				if q.Name == "upload.saveBigFilePart" {
					mu.Lock()
					calls++
					mu.Unlock()
					name := "boolFalse"
					if tc.yes {
						name = "boolTrue"
					}
					return schema.Builtin().Encode(tl.Dynamic{Name: name})
				}
				return bootstrap.FakeDefaultResult(q.Name)
			}, nil)
			r, e := TurboUploadStream(t.Context(), m, "stream.bin", bytes.NewReader(make([]byte, tc.n)), TransferOptions{PartSize: 4096, MaxParts: 1})
			mu.Lock()
			defer mu.Unlock()
			if r != nil || !errors.Is(e, ErrTransfer) || calls != tc.wantCalls {
				t.Fatalf("calls=%d result=%v err=%v", calls, r, e)
			}
		})
	}
}

func TestStreamUploadReadFailureNeverFinalizes(t *testing.T) {
	cause := errors.New("source interrupted")
	r := io.MultiReader(bytes.NewReader(make([]byte, 4096)), syntheticRead(func([]byte) (int, error) { return 0, cause }))
	var mu sync.Mutex
	var totals []int32
	_, m := startFakeManaged(t, func(q tl.Dynamic) ([]byte, error) {
		if q.Name == "upload.saveBigFilePart" {
			mu.Lock()
			totals = append(totals, q.Fields["file_total_parts"].(int32))
			mu.Unlock()
			return schema.Builtin().Encode(tl.Dynamic{Name: "boolTrue"})
		}
		return bootstrap.FakeDefaultResult(q.Name)
	}, nil)
	out, e := TurboUploadStream(t.Context(), m, "partial.bin", r, TransferOptions{PartSize: 4096})
	mu.Lock()
	defer mu.Unlock()
	if out != nil || !errors.Is(e, cause) || len(totals) != 1 || totals[0] != -1 {
		t.Fatalf("out=%v totals=%v err=%v", out, totals, e)
	}
}

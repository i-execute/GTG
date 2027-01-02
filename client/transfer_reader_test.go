package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync/atomic"
	"testing"

	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

type syntheticRead func([]byte) (int, error)

func (f syntheticRead) Read(p []byte) (int, error) { return f(p) }

func TestUploadSurfacesReaderErrorEvenAtExactBoundary(t *testing.T) {
	for _, tc := range []struct {
		name          string
		size          int64
		bytes         int
		readErr, want error
	}{
		{"full_errored", 1024, 1024, io.ErrClosedPipe, io.ErrClosedPipe},
		{"unknown_broken", -1, 31, io.ErrUnexpectedEOF, io.ErrUnexpectedEOF},
		{"known_short", 1024, 31, io.EOF, io.ErrUnexpectedEOF},
		{"known_final_eof", 31, 31, io.EOF, nil},
		{"unknown_final_eof", -1, 31, io.EOF, nil},
		{"wrapped_eof", -1, 31, fmt.Errorf("done: %w", io.EOF), nil},
		{"bad_reader_negative", 1024, -1, nil, ErrTransfer},
		{"bad_reader_oversize", 1024, 2048, nil, ErrTransfer},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gate := make(chan struct{})
			close(gate)
			var dialed atomic.Int32
			plan, _ := builtinSnapshot().Registry.PlanByName("boolTrue")
			m, e := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) {
				dialed.Add(1)
				return &budgetTestSession{gate: gate, ack: tlpack.NewObject(plan)}, nil
			}, nil, RetryPolicy{})
			if e != nil {
				t.Fatal(e)
			}
			defer m.Close()
			var calls int
			r := syntheticRead(func(p []byte) (int, error) {
				calls++
				if calls > 1 {
					return 0, io.EOF
				}
				return tc.bytes, tc.readErr
			})
			res, e := TurboUpload(t.Context(), m, "synthetic", r, tc.size, TransferOptions{PartSize: 1024})
			if tc.want != nil {
				if res != nil || !errors.Is(e, tc.want) || dialed.Load() != 0 {
					t.Fatal(res, e, dialed.Load())
				}
			} else if e != nil || res == nil || res.Size != int64(tc.bytes) || dialed.Load() != 1 {
				t.Fatal(res, e, dialed.Load())
			}
		})
	}
}

func TestUploadReaderProgressAndCancellation(t *testing.T) {
	var calls int
	zero := syntheticRead(func(p []byte) (int, error) {
		calls++
		if calls > 120 {
			t.Fatal("unbounded read loop")
		}
		return 0, nil
	})
	if n, e := readTransferChunk(t.Context(), zero, make([]byte, 16)); n != 0 || !errors.Is(e, io.ErrNoProgress) || calls != 100 {
		t.Fatal(n, e, calls)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	calls = 0
	r := syntheticRead(func(p []byte) (int, error) { calls++; cancel(); return 1, nil })
	if n, e := readTransferChunk(ctx, r, make([]byte, 16)); n != 1 || !errors.Is(e, context.Canceled) || calls != 1 {
		t.Fatal(n, e, calls)
	}
	calls = 0
	interspersed := syntheticRead(func(p []byte) (int, error) {
		calls++
		if calls%91 == 0 {
			return 1, nil
		}
		return 0, nil
	})
	if n, e := readTransferChunk(t.Context(), interspersed, make([]byte, 3)); n != 3 || e != nil {
		t.Fatal(n, e, calls)
	}
}

func TestDynamicResultVectorIndexNeverWrapsOrDefaults(t *testing.T) {
	r := &Result{value: tl.Dynamic{Fields: map[string]any{"items": []any{int32(1), int32(2)}}}}
	for _, seg := range []string{"", "18446744073709551616", "18446744073709551617", "18446744073709551616000000000001", "+0", "-0", " 0", "0x1", "１", "2"} {
		if v := r.Get("items." + seg); v != nil {
			t.Errorf("%q returned %v", seg, v)
		}
	}
	for _, seg := range []string{"1", "01", "000001"} {
		if v := r.Get("items." + seg); v != int32(2) {
			t.Error(seg, v)
		}
	}
}

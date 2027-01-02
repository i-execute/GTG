package client

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/views"
)

func refFixtureError(code int32, message string) ([]byte, error) {
	return schema.Builtin().Encode(tl.Dynamic{Name: "rpc_error", Fields: map[string]any{"error_code": code, "error_message": message}})
}

func refFixtureFile(data []byte) ([]byte, error) {
	return schema.Builtin().Encode(tl.Dynamic{Name: "upload.file", Fields: map[string]any{"type": tl.Dynamic{Name: "storage.filePartial"}, "mtime": int32(0), "bytes": data}})
}

func TestDownloadFileReferenceOnlyRetriesFailedParts(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	const part = 4096
	file := make([]byte, part*5)
	for i := range file {
		file[i] = byte(i/part + 1)
	}
	seen := map[int64]map[string]int{}
	oldParts := make(chan struct{})
	var seenMu sync.Mutex
	var callbacks atomic.Int32
	_, primary := startFakeManaged(t, func(q tl.Dynamic) ([]byte, error) {
		if q.Name != "upload.getFile" {
			if q.Name != "help.getConfig" {
				t.Errorf("unexpected auxiliary query %s", q.Name)
			}
			return bootstrap.FakeDefaultResult(q.Name)
		}
		l := q.Fields["location"].(tl.Dynamic)
		if l.Name != "inputPhotoFileLocation" || l.Fields["id"] != int64(72) || l.Fields["access_hash"] != int64(95) || l.Fields["thumb_size"] != "x" {
			return nil, fmt.Errorf("file identity changed: %s", l.Name)
		}
		ref := string(l.Fields["file_reference"].([]byte))
		off := q.Fields["offset"].(int64)
		seenMu.Lock()
		if seen[off] == nil {
			seen[off] = map[string]int{}
		}
		seen[off][ref]++
		if len(seen) == 5 && ref == "old" {
			select {
			case <-oldParts:
			default:
				close(oldParts)
			}
		}
		seenMu.Unlock()
		if off > 0 && ref == "old" {
			if off/part%2 == 0 {
				return refFixtureError(400, "FILE_REFERENCE_INVALID")
			}
			return refFixtureError(400, "FILE_REFERENCE_EXPIRED")
		}
		if ref != "new" && ref != "old" {
			return nil, ErrParam
		}
		return refFixtureFile(file[off : off+part])
	}, nil)
	loc, err := views.InputPhotoFileLocation(primary.ActiveRegistry(), 72, 95, []byte("old"), "x")
	if err != nil {
		t.Fatal(err)
	}
	opts := TransferOptions{PartSize: part, ConnectionsPerDC: 1, InFlightPerConnection: 4, RefreshFileReference: func(ctx context.Context) ([]byte, error) {
		callbacks.Add(1)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-oldParts:
			return []byte("new"), nil
		}
	}}
	out, res, err := TurboDownloadBytes(ctx, primary, loc, int64(len(file)), opts)
	if err != nil || res == nil || !bytes.Equal(file, out) || callbacks.Load() != 1 {
		t.Fatalf("size=%d calls=%d err=%v", len(out), callbacks.Load(), err)
	}
	value, _ := loc.Field("file_reference")
	original, _ := value.Bytes()
	if string(original) != "old" {
		t.Fatal("caller location mutated")
	}
	seenMu.Lock()
	defer seenMu.Unlock()
	for i := 0; i < 5; i++ {
		m := seen[int64(i*part)]
		if m["old"] != 1 || (i == 0 && m["new"] != 0) || (i > 0 && m["new"] != 1) {
			t.Fatalf("offset %d requests: %v", i*part, m)
		}
	}
}

func TestFileReferenceProbeAndErrorBoundaries(t *testing.T) {
	sourceErr := errors.New("source unavailable")
	for _, tc := range []struct {
		name            string
		code            int32
		message         string
		calls, requests int
		success         bool
	}{
		{"refresh", 400, "FILE_REFERENCE_EXPIRED", 1, 2, true}, {"disabled", 400, "FILE_REFERENCE_EXPIRED", 0, 1, false},
		{"refresh_invalid", 400, "FILE_REFERENCE_INVALID", 1, 2, true}, {"still_invalid", 400, "FILE_REFERENCE_INVALID", 1, 2, false},
		{"wrong_code", 403, "FILE_REFERENCE_EXPIRED", 0, 1, false}, {"wrong_code_invalid", 403, "FILE_REFERENCE_INVALID", 0, 1, false},
		{"file_id", 400, "FILE_ID_INVALID", 0, 1, false}, {"indexed", 400, "FILE_REFERENCE_0_INVALID", 0, 1, false},
		{"empty_rpc", 400, "FILE_REFERENCE_EMPTY", 0, 1, false},
		{"unrelated", 400, "FILE_TOKEN_INVALID", 0, 1, false}, {"empty", 400, "FILE_REFERENCE_EXPIRED", 1, 1, false},
		{"unchanged", 400, "FILE_REFERENCE_EXPIRED", 1, 1, false}, {"too_large", 400, "FILE_REFERENCE_EXPIRED", 1, 1, false},
		{"callback_error", 400, "FILE_REFERENCE_EXPIRED", 1, 1, false}, {"canceled", 400, "FILE_REFERENCE_EXPIRED", 1, 1, false},
		{"still_expired", 400, "FILE_REFERENCE_EXPIRED", 1, 2, false}, {"without_reference_field", 400, "FILE_REFERENCE_EXPIRED", 0, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			var n, cb atomic.Int32
			_, primary := startFakeManaged(t, func(q tl.Dynamic) ([]byte, error) {
				if q.Name != "upload.getFile" {
					return bootstrap.FakeDefaultResult(q.Name)
				}
				if n.Add(1) == 2 && tc.success {
					l := q.Fields["location"].(tl.Dynamic)
					if string(l.Fields["file_reference"].([]byte)) != "fresh" || l.Fields["id"] != int64(567) || l.Fields["access_hash"] != int64(789) {
						return nil, ErrParam
					}
					return refFixtureFile([]byte("X"))
				}
				return refFixtureError(tc.code, tc.message)
			}, nil)
			loc, err := views.InputDocumentFileLocation(primary.ActiveRegistry(), 567, 789, []byte("orig"), "a")
			if err != nil {
				t.Fatal(err)
			}
			if tc.name == "without_reference_field" {
				p, ok := primary.ActiveRegistry().PlanByName("inputEncryptedFileLocation")
				if !ok {
					t.Fatal("no plan")
				}
				loc = tlpack.NewObject(p)
				loc.Set("id", tlpack.VInt64(8))
				loc.Set("access_hash", tlpack.VInt64(9))
			}
			opts := TransferOptions{PartSize: 4096, ConnectionsPerDC: 1, RefreshFileReference: func(context.Context) ([]byte, error) {
				cb.Add(1)
				switch tc.name {
				case "empty":
					return nil, nil
				case "unchanged":
					return []byte("orig"), nil
				case "too_large":
					return make([]byte, maxRefreshedFileReference+1), nil
				case "callback_error":
					return nil, sourceErr
				case "canceled":
					cancel()
				}
				return []byte("fresh"), nil
			}}
			if tc.name == "disabled" {
				opts.RefreshFileReference = nil
			}
			out, _, err := TurboDownloadBytes(ctx, primary, loc, 1, opts)
			var rpc *RPCError
			if n.Load() != int32(tc.requests) || cb.Load() != int32(tc.calls) || (err == nil) != tc.success {
				t.Fatalf("gets=%d cb=%d err=%v", n.Load(), cb.Load(), err)
			}
			if tc.success && string(out) != "X" {
				t.Fatal("bad result")
			}
			if !tc.success && (!errors.As(err, &rpc) || rpc.Code != int(tc.code) || rpc.Message != tc.message) {
				t.Fatalf("typed cause lost: %v", err)
			}
			if tc.name == "callback_error" && !errors.Is(err, sourceErr) {
				t.Fatal("callback cause lost")
			}
			if tc.name == "canceled" && !errors.Is(err, context.Canceled) {
				t.Fatal("cancel cause lost")
			}
		})
	}
}

func TestCDNOriginRestartPreservesFileReferenceBudget(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var gets, cdnReads, refreshes atomic.Int32
	key := bytes.Repeat([]byte{0x49}, 256)
	cdn, err := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: key, Handler: func(q tl.Dynamic) ([]byte, error) {
		if q.Name != "upload.getCdnFile" {
			return nil, fmt.Errorf("unexpected CDN method %s", q.Name)
		}
		cdnReads.Add(1)
		return refFixtureError(400, "FILE_TOKEN_INVALID")
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer cdn.Close()
	_, primary := startFakeManaged(t, func(q tl.Dynamic) ([]byte, error) {
		if q.Name != "upload.getFile" {
			return bootstrap.FakeDefaultResult(q.Name)
		}
		raw := q.Fields["location"].(tl.Dynamic).Fields["file_reference"].([]byte)
		request := gets.Add(1)
		support, _ := q.Fields["cdn_supported"].(bool)
		switch request {
		case 1:
			if !support || string(raw) != "old" {
				return nil, ErrParam
			}
		case 2:
			if !support || string(raw) != "new" {
				return nil, ErrParam
			}
			return schema.Builtin().Encode(tl.Dynamic{Name: "upload.fileCdnRedirect", Fields: map[string]any{
				"dc_id": int32(203), "file_token": []byte("placeholder"), "encryption_key": make([]byte, 32), "encryption_iv": make([]byte, 16), "file_hashes": []any{},
			}})
		case 3:
			if support || string(raw) != "new" {
				return nil, ErrParam
			}
		default:
			return nil, ErrParam
		}
		return refFixtureError(400, "FILE_REFERENCE_EXPIRED")
	}, nil)
	loc, err := views.InputDocumentFileLocation(primary.ActiveRegistry(), 1, 2, []byte("old"), "")
	if err != nil {
		t.Fatal(err)
	}
	opts := TransferOptions{PartSize: 4096, ConnectionsPerDC: 1, RefreshFileReference: func(context.Context) ([]byte, error) { refreshes.Add(1); return []byte("new"), nil },
		CDNResolver: func(_ context.Context, c Config, _ int) (Config, error) {
			c.Endpoint = cdn.Addr()
			c.AuthKey = key
			c.ServerSalt = [8]byte{}
			return c, nil
		}}
	_, _, err = TurboDownloadBytes(ctx, primary, loc, 5, opts)
	var rpc *RPCError
	if !errors.As(err, &rpc) || rpc.Message != "FILE_REFERENCE_EXPIRED" || refreshes.Load() != 1 || gets.Load() != 3 || cdnReads.Load() != 1 {
		t.Fatalf("gets=%d CDN=%d refreshes=%d err=%v", gets.Load(), cdnReads.Load(), refreshes.Load(), err)
	}
}

func TestDownloadReferenceCanceledWaitDoesNotCancelSharedRefresh(t *testing.T) {
	loc, err := views.InputDocumentFileLocation(builtinSnapshot().Registry, 1, 2, []byte("old"), "")
	if err != nil {
		t.Fatal(err)
	}
	entered := make(chan struct{})
	release := make(chan struct{})
	bytesOwnedByCaller := []byte("new")
	state := newDownloadReference(loc, func(context.Context) ([]byte, error) { close(entered); <-release; return bytesOwnedByCaller, nil })
	done := make(chan error, 1)
	go func() { _, e := state.renew(t.Context()); done <- e }()
	<-entered
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := state.renew(ctx); !errors.Is(err, context.Canceled) {
		close(release)
		t.Fatal(err)
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	bytesOwnedByCaller[0] = 'X'
	fresh, err := state.renew(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	field, _ := fresh.Field("file_reference")
	stored, _ := field.Bytes()
	if string(stored) != "new" {
		t.Fatal("replacement bytes alias caller")
	}
}

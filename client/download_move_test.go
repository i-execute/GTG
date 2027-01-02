package client

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/views"
)

func TestManagedMidFileMoveRestartsFromVerifiedDestination(t *testing.T) {
	for _, tc := range []struct {
		name      string
		size      int64
		target    int
		remoteLen int
		cycle     bool
		reference string
	}{{"known", 8193, 0, 8193, false, ""}, {"explicit", 8193, 2, 8193, false, ""}, {"unknown_shorter", -1, 2, 3, false, ""}, {"cycle", 8193, 2, 8193, true, ""},
		{"renew_before_move", 8193, 2, 8193, false, "origin"},
		{"renew_after_move", 8193, 2, 8193, false, "destination"},
		{"invalid_again_after_move", 8193, 2, 8193, false, "twice"}} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
			defer cancel()
			enc := func(name string, fields map[string]any) ([]byte, error) {
				return schema.Builtin().Encode(tl.Dynamic{Name: name, Fields: fields})
			}
			data := func(b []byte) ([]byte, error) {
				return enc("upload.file", map[string]any{"type": tl.Dynamic{Name: "storage.filePartial"}, "mtime": int32(1), "bytes": b})
			}
			move := func(to string) ([]byte, error) {
				return enc("rpc_error", map[string]any{"error_code": int32(303), "error_message": "FILE_MIGRATE_" + to})
			}
			var exported, imported, originReads, destReads, renewals atomic.Int32
			validateReference := func(q tl.Dynamic, destination bool) bool {
				if tc.reference == "" {
					return true
				}
				ref := q.Fields["location"].(tl.Dynamic).Fields["file_reference"].([]byte)
				switch string(ref) {
				case "old":
					if (tc.reference == "origin" || tc.reference == "twice") && destination {
						t.Error("lost renewed reference on migration")
					}
					return !destination && tc.reference == "destination"
				case "new":
					if renewals.Load() != 1 {
						t.Error("used another reference before renewal")
					}
					return !(destination && tc.reference == "twice")
				default:
					t.Error("unrecognized file reference")
					return false
				}
			}
			_, primary := startFakeManaged(t, func(q tl.Dynamic) ([]byte, error) {
				switch q.Name {
				case "auth.exportAuthorization":
					exported.Add(1)
					return enc("auth.exportedAuthorization", map[string]any{"id": int64(33), "bytes": []byte("file-ticket")})
				case "upload.getFile":
					originReads.Add(1)
					if !validateReference(q, false) {
						return refFixtureError(400, "FILE_REFERENCE_EXPIRED")
					}
					off := q.Fields["offset"].(int64)
					if off == 0 {
						return data(bytes.Repeat([]byte{22}, 4096))
					}
					return move("4")
				}
				return bootstrap.FakeDefaultResult(q.Name)
			}, nil)
			primary.configMu.Lock()
			primary.config.DC = 2
			primary.configMu.Unlock()
			key := bytes.Repeat([]byte{88}, 256)
			salt := [8]byte{7}
			content := bytes.Repeat([]byte{77}, tc.remoteLen)
			dest, e := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: key, Salt: salt, Handler: func(q tl.Dynamic) ([]byte, error) {
				switch q.Name {
				case "auth.importAuthorization":
					imported.Add(1)
					user, _ := bootstrap.FakeDynamic("user", map[string]any{"id": int64(33)})
					return enc("auth.authorization", map[string]any{"flags": int32(0), "user": user})
				case "upload.getFile":
					destReads.Add(1)
					if !validateReference(q, true) {
						return refFixtureError(400, "FILE_REFERENCE_INVALID")
					}
					if tc.cycle {
						return move("2")
					}
					off := min(int(q.Fields["offset"].(int64)), len(content))
					return data(content[off:min(off+4096, len(content))])
				}
				return bootstrap.FakeDefaultResult(q.Name)
			}})
			if e != nil {
				t.Fatal(e)
			}
			t.Cleanup(func() { _ = dest.Close() })
			var initial []byte
			if tc.reference != "" {
				initial = []byte("old")
			}
			loc, e := views.InputDocumentFileLocation(primary.ActiveRegistry(), 1, 2, initial, "")
			if e != nil {
				t.Fatal(e)
			}
			var sink sliceWriterAt
			var progress []int64
			opts := TransferOptions{TargetDC: tc.target, ConnectionsPerDC: 1, InFlightPerConnection: 1, PartSize: 4096, OnProgress: func(done, _ int64) { progress = append(progress, done) }, DCResolver: func(ctx context.Context, base Config, dc int) (Config, error) {
				if dc != 4 {
					return Config{}, ErrParam
				}
				base.DC = 4
				base.AuthKey = bytes.Clone(key)
				base.ServerSalt = salt
				base.Endpoint = dest.Addr()
				return base, nil
			}}
			if tc.reference != "" {
				opts.RefreshFileReference = func(context.Context) ([]byte, error) { renewals.Add(1); return []byte("new"), nil }
			}
			r, e := TurboDownload(ctx, primary, loc, tc.size, &sink, opts)
			if tc.reference == "twice" {
				var rpc *RPCError
				if r != nil || !errors.As(e, &rpc) || rpc.Message != "FILE_REFERENCE_INVALID" {
					t.Fatalf("second rejected reference: %v %v", r, e)
				}
			} else if tc.cycle {
				var rpc *RPCError
				if r != nil || !errors.As(e, &rpc) || rpc.Message != "FILE_MIGRATE_2" {
					t.Fatalf("cycle: %v %v", r, e)
				}
			} else if tc.remoteLen < 4096 {
				if r != nil || !errors.Is(e, ErrTransfer) {
					t.Fatalf("shorter: %v %v", r, e)
				}
			} else if e != nil || r == nil || r.DC != 4 || !bytes.Equal(sink.buf, content) || !reflect.DeepEqual(progress, []int64{4096, 8192, 8193}) {
				t.Fatalf("received=%d route=%v err=%v progress=%v", len(sink.buf), r, e, progress)
			}
			wantOrigin := int32(2)
			if tc.reference == "origin" || tc.reference == "twice" {
				wantOrigin++
			}
			if tc.reference != "" && renewals.Load() != 1 {
				t.Fatal("reference refresh budget", renewals.Load())
			}
			if exported.Load() != 1 || imported.Load() != 1 || originReads.Load() != wantOrigin || destReads.Load() < 1 {
				t.Fatal(exported.Load(), imported.Load(), originReads.Load(), destReads.Load())
			}
			if primary.currentDC() != 2 {
				t.Fatal("moved the account")
			}
		})
	}
}

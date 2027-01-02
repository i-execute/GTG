package tgdial

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/turbo"
)

type singleFileLane struct{ f turbo.FileClient }

func (d singleFileLane) DialFileDC(context.Context, int32) (turbo.FileClient, error) { return d.f, nil }
func TestNativeFileRetryRequiresChangedInput(t *testing.T) {
	for _, tc := range []struct {
		name    string
		code    int32
		message string
		changes bool
	}{{"expired_ref", 400, "FILE_REFERENCE_EXPIRED", true}, {"bad_part", 400, "FILE_PART_INVALID", true}, {"need_permission", 403, "FORBIDDEN", true}, {"account_route", 303, "USER_MIGRATE_5", true}, {"server_transient", 500, "INTERNAL_SERVER_ERROR", false}, {"future_400", 400, "SOME_NEW_TRANSIENT", false}} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			l := fileHandler(t, func(q tl.Dynamic) ([]byte, error) {
				if q.Name == "upload.getFile" {
					if calls.Add(1) == 1 {
						return wireObject("rpc_error", map[string]any{"error_code": tc.code, "error_message": tc.message})
					}
					return wireObject("upload.file", map[string]any{"type": tl.Dynamic{Name: "storage.filePartial"}, "mtime": int32(1), "bytes": []byte("doc")})
				}
				return bootstrap.FakeDefaultResult(q.Name)
			})
			ref, e := DocumentRef(1, 2, nil)
			if e != nil {
				t.Fatal(e)
			}
			data, _, e := turbo.Download(t.Context(), singleFileLane{l}, turbo.DownloadTarget{DC: 2, Ref: ref, Size: 3}, turbo.Options{Lanes: 1, PartSize: 4096, MaxRetries: 2})
			if tc.changes {
				var rpc *client.RPCError
				if !errors.Is(e, turbo.ErrRetryNeedsChange) || !errors.As(e, &rpc) || rpc.Message != tc.message || calls.Load() != 1 || data != nil {
					t.Fatal(data, e, calls.Load())
				}
			} else if e != nil || string(data) != "doc" || calls.Load() != 2 {
				t.Fatal(data, e, calls.Load())
			}
		})
	}
}

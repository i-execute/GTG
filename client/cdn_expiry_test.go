package client

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/views"
)

func TestCDNExpiryUsesOriginOnlyForExplicitTokenErrors(t *testing.T) {
	for _, tc := range []struct {
		name, flow, message string
		code                int32
		fallback, success   bool
	}{
		{"expired_get_first", "first", "FILE_TOKEN_INVALID", 400, true, true},
		{"expired_get_after_write", "partial", "FILE_TOKEN_INVALID", 400, true, true},
		{"expired_file_on_reupload", "reupload", "FILE_TOKEN_INVALID", 400, true, true},
		{"expired_request_on_reupload", "reupload", "REQUEST_TOKEN_INVALID", 400, true, true},
		{"unexpected_get_error", "first", "REQUEST_TOKEN_INVALID", 400, false, false},
		{"wrong_error_code", "first", "FILE_TOKEN_INVALID", 500, false, false},
		{"hash_fetch_error", "hash", "FILE_TOKEN_INVALID", 400, false, false},
		{"smaller_origin_after_write", "short_origin", "FILE_TOKEN_INVALID", 400, true, false},
		{"second_redirect_without_support", "repeat_redirect", "FILE_TOKEN_INVALID", 400, true, false},
		{"unknown_length_requires_empty", "short_cdn", "", 0, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			encode := func(name string, vals map[string]any) ([]byte, error) {
				return schema.Builtin().Encode(tl.Dynamic{Name: name, Fields: vals})
			}
			rpcErr := func() ([]byte, error) {
				return encode("rpc_error", map[string]any{"error_code": tc.code, "error_message": tc.message})
			}
			plain := bytes.Repeat([]byte{0x42}, 4096+11)
			if tc.flow == "short_cdn" {
				plain = plain[:11]
			}
			key, iv := bytes.Repeat([]byte{0x22}, 32), bytes.Repeat([]byte{0x33}, 16)
			cipher := make([]byte, len(plain))
			if err := core.CTRCDN(cipher, key, iv, plain, 0); err != nil {
				t.Fatal(err)
			}
			firstLen := min(4096, len(plain))
			sum := sha256.Sum256(plain[:firstLen])
			hashes := []any{tl.Dynamic{Name: "fileHash", Fields: map[string]any{"offset": int64(0), "limit": int32(firstLen), "hash": sum[:]}}}
			if tc.flow == "hash" {
				hashes = nil
			}
			redirect := func() ([]byte, error) {
				return encode("upload.fileCdnRedirect", map[string]any{"dc_id": int32(203), "file_token": []byte("file"), "encryption_key": key, "encryption_iv": iv, "file_hashes": hashes})
			}
			var probe, replacement, resolves, empty atomic.Int32
			_, origin := startFakeManaged(t, func(q tl.Dynamic) ([]byte, error) {
				switch q.Name {
				case "upload.getFile":
					off := int(q.Fields["offset"].(int64))
					if cdn, _ := q.Fields["cdn_supported"].(bool); cdn {
						probe.Add(1)
						return redirect()
					}
					if off == 0 {
						replacement.Add(1)
					}
					if tc.flow == "repeat_redirect" {
						return redirect()
					}
					src := plain
					if tc.flow == "short_origin" {
						src = src[:5]
					}
					var data []byte
					if off < len(src) {
						data = src[off:min(off+4096, len(src))]
					}
					return encode("upload.file", map[string]any{"type": tl.Dynamic{Name: "storage.filePartial"}, "mtime": int32(0), "bytes": data})
				case "upload.reuploadCdnFile", "upload.getCdnFileHashes":
					return rpcErr()
				default:
					return bootstrap.FakeDefaultResult(q.Name)
				}
			}, nil)
			cdnKey := bytes.Repeat([]byte{0x51}, 256)
			srv, err := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: cdnKey, Handler: func(q tl.Dynamic) ([]byte, error) {
				if q.Name != "upload.getCdnFile" {
					t.Errorf("unexpected CDN method %s", q.Name)
					return nil, ErrParam
				}
				off := int(q.Fields["offset"].(int64))
				switch tc.flow {
				case "partial", "short_origin", "hash", "short_cdn":
					if off == 0 {
						return encode("upload.cdnFile", map[string]any{"bytes": cipher[:firstLen]})
					}
					if tc.flow == "short_cdn" {
						empty.Add(1)
						return encode("upload.cdnFile", map[string]any{"bytes": []byte{}})
					}
				case "reupload":
					return encode("upload.cdnFileReuploadNeeded", map[string]any{"request_token": []byte("renew")})
				}
				return rpcErr()
			}})
			if err != nil {
				t.Fatal(err)
			}
			defer srv.Close()
			loc, err := views.InputDocumentFileLocation(origin.ActiveRegistry(), 1, 7, nil, "")
			if err != nil {
				t.Fatal(err)
			}
			opts := TransferOptions{PartSize: 4096, ConnectionsPerDC: 1, InFlightPerConnection: 1,
				CDNResolver: func(_ context.Context, in Config, _ int) (Config, error) {
					resolves.Add(1)
					in.Endpoint = srv.Addr()
					in.AuthKey = cdnKey
					in.ServerSalt = [8]byte{}
					return in, nil
				}}
			var last int64
			opts.OnProgress = func(n, _ int64) {
				if n <= last {
					t.Errorf("non-monotonic progress %d <= %d", n, last)
				}
				last = n
			}
			size := int64(len(plain))
			if tc.flow == "short_cdn" || tc.flow == "short_origin" {
				size = 0
			}
			var dst sliceWriterAt
			res, err := TurboDownload(ctx, origin, loc, size, &dst, opts)
			if tc.success {
				if err != nil || res == nil || res.CDNVerified == tc.fallback || !bytes.Equal(dst.buf, plain) || last != int64(len(plain)) {
					t.Fatalf("res=%+v err=%v written=%d progress=%d", res, err, len(dst.buf), last)
				}
			} else if err == nil || res != nil {
				t.Fatalf("expected error, got result %+v", res)
			}
			if tc.flow == "short_origin" && !errors.Is(err, ErrTransfer) {
				t.Fatalf("short replacement: %v", err)
			}
			if probe.Load() != 1 || resolves.Load() != 1 || tc.fallback != (replacement.Load() == 1) {
				t.Fatalf("probe=%d resolutions=%d replacements=%d", probe.Load(), resolves.Load(), replacement.Load())
			}
			if tc.flow == "short_cdn" && empty.Load() != 1 {
				t.Fatalf("unknown length accepted without confirming EOF (requests=%d)", empty.Load())
			}
		})
	}
}

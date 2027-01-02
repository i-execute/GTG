package client

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

type moveNonseekSource struct{ io.Reader }
type moveFailedSeekSource struct{ *bytes.Reader }

func (s *moveFailedSeekSource) Seek(off int64, whence int) (int64, error) {
	if whence == io.SeekStart {
		return 0, io.ErrClosedPipe
	}
	return s.Reader.Seek(off, whence)
}
func TestManagedMidUploadMovesOnlyReplayableSource(t *testing.T) {
	for _, mode := range []string{"known", "unknown", "nonseek", "failed_seek", "cycle"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
			defer cancel()
			enc := func(name string, fields map[string]any) ([]byte, error) {
				return schema.Builtin().Encode(tl.Dynamic{Name: name, Fields: fields})
			}
			move := func(to string) ([]byte, error) {
				return enc("rpc_error", map[string]any{"error_code": int32(303), "error_message": "FILE_MIGRATE_" + to})
			}
			var exports, imports, srcParts, dstParts atomic.Int32
			_, primary := startFakeManaged(t, func(q tl.Dynamic) ([]byte, error) {
				switch q.Name {
				case "auth.exportAuthorization":
					exports.Add(1)
					return enc("auth.exportedAuthorization", map[string]any{"id": int64(33), "bytes": []byte("file-ticket")})
				case "upload.saveFilePart":
					srcParts.Add(1)
					if q.Fields["file_part"] == int32(1) {
						return move("4")
					}
					return enc("boolTrue", nil)
				}
				return bootstrap.FakeDefaultResult(q.Name)
			}, nil)
			primary.configMu.Lock()
			primary.config.DC = 2
			primary.configMu.Unlock()
			key := bytes.Repeat([]byte{80}, 256)
			salt := [8]byte{4}
			want := make([]byte, 8193)
			for i := range want {
				want[i] = byte(i*53 + 7)
			}
			var savedMu sync.Mutex
			var saved []byte
			dest, e := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: key, Salt: salt, Handler: func(q tl.Dynamic) ([]byte, error) {
				switch q.Name {
				case "auth.importAuthorization":
					imports.Add(1)
					return enc("auth.authorization", map[string]any{"flags": int32(0), "user": tl.Dynamic{Name: "userEmpty", Fields: map[string]any{"id": int64(33)}}})
				case "upload.saveFilePart":
					idx := dstParts.Add(1) - 1
					if q.Fields["file_part"] != idx {
						t.Error("wrong part", q.Fields["file_part"], idx)
					}
					if mode == "cycle" {
						return move("2")
					}
					savedMu.Lock()
					saved = append(saved, q.Fields["bytes"].([]byte)...)
					savedMu.Unlock()
					return enc("boolTrue", nil)
				}
				return bootstrap.FakeDefaultResult(q.Name)
			}})
			if e != nil {
				t.Fatal(e)
			}
			t.Cleanup(func() { _ = dest.Close() })
			var progress []int64
			opts := TransferOptions{PartSize: 4096, ConnectionsPerDC: 1, InFlightPerConnection: 1, TargetDC: 2, DCResolver: func(ctx context.Context, c Config, dc int) (Config, error) {
				if dc != 4 {
					return Config{}, ErrParam
				}
				c.AuthKey = bytes.Clone(key)
				c.Endpoint = dest.Addr()
				c.ServerSalt = salt
				c.DC = 4
				return c, nil
			}, OnProgress: func(done, _ int64) { progress = append(progress, done) }}
			raw := bytes.NewReader(append([]byte("xx"), want...))
			_, _ = raw.Seek(2, io.SeekStart)
			var source io.Reader = raw
			size := int64(len(want))
			switch mode {
			case "unknown":
				size = -1
			case "nonseek":
				source = moveNonseekSource{raw}
			case "failed_seek":
				source = &moveFailedSeekSource{raw}
			}
			result, e := TurboUpload(ctx, primary, "file.bin", source, size, opts)
			savedMu.Lock()
			defer savedMu.Unlock()
			if mode == "known" || mode == "unknown" {
				if e != nil || result == nil || result.SHA256 != sha256.Sum256(want) || !bytes.Equal(saved, want) || dstParts.Load() != 3 || !reflect.DeepEqual(progress, []int64{4096, 8192, 8193}) {
					t.Fatalf("saved=%d result=%v err=%v progress=%v", len(saved), result, e, progress)
				}
			} else {
				var rpc *RPCError
				if result != nil || !errors.Is(e, ErrTransfer) || !errors.As(e, &rpc) {
					t.Fatalf("bad failure: %v %v", result, e)
				}
				if mode == "failed_seek" && !errors.Is(e, io.ErrClosedPipe) {
					t.Fatal(e)
				}
				if mode != "cycle" && exports.Load() != 0 {
					t.Fatal("attempted unreplayable migration")
				}
			}
			if srcParts.Load() != 2 || primary.currentDC() != 2 {
				t.Fatal(srcParts.Load(), primary.currentDC())
			}
		})
	}
}

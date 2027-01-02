package client

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/views"
)

func mediaDCOption(dc int, ip string, flags ...string) tl.Dynamic {
	f := map[string]any{"id": int32(dc), "ip_address": ip, "port": int32(443)}
	for _, flag := range flags {
		if flag == "secret" {
			f[flag] = []byte("synthetic")
		} else {
			f[flag] = true
		}
	}
	return tl.Dynamic{Name: "dcOption", Fields: f}
}
func mediaDCConfig(this int, opts ...tl.Dynamic) ([]byte, error) {
	list := make([]any, len(opts))
	for i, v := range opts {
		list[i] = v
	}
	r, err := bootstrap.FakeDynamic("config", map[string]any{"this_dc": int32(this), "dc_options": list})
	if err != nil {
		return nil, err
	}
	return schema.Builtin().Encode(r)
}

func TestVerifiedMediaLaneMatrix(t *testing.T) {
	for _, target := range []int{0, 4} {
		for _, inflight := range []int{1, 2} {
			t.Run(fmt.Sprintf("dc%d-inflight%d", target, inflight), func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
				defer cancel()
				actual := target
				if actual == 0 {
					actual = 2
				}
				var exported, imported, mediaDials, envelopes, work atomic.Int32
				_, home := startFakeManaged(t, func(q tl.Dynamic) ([]byte, error) {
					switch q.Name {
					case "help.getConfig":
						return mediaDCConfig(2, mediaDCOption(actual, "192.0.2.1"), mediaDCOption(actual, "192.0.2.8", "media_only", "cdn"), mediaDCOption(actual, "192.0.2.4", "media_only"))
					case "auth.exportAuthorization":
						if q.Fields["dc_id"] != int32(4) || target == 0 {
							t.Error("wrong export")
						}
						exported.Add(1)
						return schema.Builtin().Encode(tl.Dynamic{Name: "auth.exportedAuthorization", Fields: map[string]any{"id": int64(19), "bytes": []byte("example")}})
					default:
						t.Errorf("unexpected home work %q", q.Name)
						return nil, ErrParam
					}
				}, nil)
				targetCfg := home.Config()
				if target != 0 {
					targetCfg.AuthKey = bytes.Repeat([]byte{0x39}, 256)
				}
				control, err := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: targetCfg.AuthKey, Salt: targetCfg.ServerSalt, Handler: func(q tl.Dynamic) ([]byte, error) {
					if q.Name == "help.getConfig" {
						return bootstrap.FakeDefaultResult(q.Name)
					}
					if q.Name != "auth.importAuthorization" {
						t.Errorf("unexpected control query %q", q.Name)
						return nil, ErrParam
					}
					if imported.Add(1) != 1 {
						t.Error("duplicate import")
					}
					u, _ := bootstrap.FakeDynamic("user", map[string]any{"id": int64(19)})
					a, _ := bootstrap.FakeDynamic("auth.authorization", map[string]any{"user": u})
					return schema.Builtin().Encode(a)
				}})
				if err != nil {
					t.Fatal(err)
				}
				defer control.Close()
				mserver, err := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: targetCfg.AuthKey, Salt: targetCfg.ServerSalt, ObserveRequest: func(q tl.Dynamic) {
					if q.Name != "invokeWithLayer" {
						return
					}
					init, ok := q.Fields["query"].(tl.Dynamic)
					if !ok || init.Name != "initConnection" || init.Fields["api_id"] != int32(7) || init.Fields["device_model"] != "test" {
						t.Error("wrong media initialization")
						return
					}
					file, ok := init.Fields["query"].(tl.Dynamic)
					if !ok || file.Name != "upload.saveFilePart" {
						t.Error("unrelated method in first media request")
						return
					}
					envelopes.Add(1)
				}, Handler: func(q tl.Dynamic) ([]byte, error) {
					if q.Name != "upload.saveFilePart" {
						t.Errorf("media-only endpoint got %s", q.Name)
						return nil, ErrParam
					}
					if actual == 4 && imported.Load() != 1 {
						t.Error("file work before foreign import")
					}
					work.Add(1)
					return schema.Builtin().Encode(tl.Dynamic{Name: "boolTrue"})
				}})
				if err != nil {
					t.Fatal(err)
				}
				defer mserver.Close()
				options := TransferOptions{UseMediaDC: true, ConnectionsPerDC: 3, InFlightPerConnection: inflight, Retry: RetryPolicy{MaxAttempts: 1}, DCResolver: func(_ context.Context, c Config, dc int) (Config, error) {
					if dc != 4 || target == 0 {
						return Config{}, ErrParam
					}
					c.DC = 4
					c.Endpoint = control.Addr()
					c.AuthKey = targetCfg.AuthKey
					return c, nil
				}, Dialer: func(ctx context.Context, c Config) (RPCSession, error) {
					if c.mediaOnly {
						if c.Endpoint != "192.0.2.4:443" || c.DC != actual || c.cdnOnly || len(c.APIHash) > 0 || !bytes.Equal(c.AuthKey, targetCfg.AuthKey) {
							return nil, ErrParam
						}
						c.Endpoint = mserver.Addr()
						mediaDials.Add(1)
					} else if c.Endpoint != control.Addr() {
						return nil, ErrParam
					}
					return Dial(ctx, c)
				}}
				pool, dc, err := openLanePool(ctx, home, target, options)
				if err != nil {
					t.Fatal(err)
				}
				defer pool.close()
				if dc != actual || len(pool.lanes) != 3 {
					t.Fatal(dc, len(pool.lanes))
				}
				req, err := views.UploadSaveFilePart(home.ActiveRegistry(), 1, 1, []byte{7})
				if err != nil {
					t.Fatal(err)
				}
				for _, m := range pool.lanes {
					other, _ := views.HelpGetConfig(m.ActiveRegistry())
					if _, err := m.CallObject(ctx, other); !errors.Is(err, ErrParam) {
						t.Fatalf("unrelated media request = %v", err)
					}
					for range 2 {
						if _, err = m.CallObject(ctx, req); err != nil {
							t.Fatal(err)
						}
					}
				}
				if mediaDials.Load() != 3 || envelopes.Load() != 3 || work.Load() != 6 {
					t.Fatalf("dials=%d init=%d work=%d", mediaDials.Load(), envelopes.Load(), work.Load())
				}
				want := int32(0)
				if actual == 4 {
					want = 1
				}
				if exported.Load() != want || imported.Load() != want {
					t.Fatal(exported.Load(), imported.Load())
				}
			})
		}
	}
}

func TestMediaSelectionCannotFallBackToOrdinaryRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		option tl.Dynamic
		this   int
	}{
		{"no_media_flag", mediaDCOption(2, "192.0.2.4"), 2},
		{"wrong_id", mediaDCOption(4, "192.0.2.4", "media_only"), 2},
		{"cdn", mediaDCOption(2, "192.0.2.4", "cdn", "media_only"), 2},
		{"invalid_same_family", mediaDCOption(2, "2001:db8::4", "media_only"), 2},
		{"private", mediaDCOption(2, "10.0.0.4", "media_only"), 2},
		{"tcpo_only", mediaDCOption(2, "192.0.2.4", "media_only", "tcpo_only"), 2},
		{"secret", mediaDCOption(2, "192.0.2.4", "media_only", "secret"), 2},
		{"unknown_home", mediaDCOption(2, "192.0.2.4", "media_only"), 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var dials atomic.Int32
			_, h := startFakeManaged(t, func(q tl.Dynamic) ([]byte, error) {
				if q.Name != "help.getConfig" {
					t.Errorf("unrequested home operation %q", q.Name)
				}
				return mediaDCConfig(tc.this, tc.option)
			}, nil)
			p, _, e := openLanePool(t.Context(), h, 0, TransferOptions{UseMediaDC: true, ConnectionsPerDC: 3, Dialer: func(context.Context, Config) (RPCSession, error) { dials.Add(1); return nil, ErrParam }})
			if !errors.Is(e, ErrTransfer) || p != nil || dials.Load() != 0 {
				t.Fatal(p, e, dials.Load())
			}
		})
	}
}

func TestTurboDownloadUsesMediaForProbeMigrationAndChunks(t *testing.T) {
	for _, test := range []struct {
		name  string
		size  int
		other bool
	}{{"home_short", 31, false}, {"home_multi", 32795, false}, {"foreign_migrate", 32795, true}} {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
			defer cancel()
			data := make([]byte, test.size)
			for i := range data {
				data[i] = byte((i * 97) % 251)
			}
			var originFile, homeMedia, foreignMedia, exports, imports atomic.Int32
			_, h := startFakeManaged(t, func(q tl.Dynamic) ([]byte, error) {
				if q.Name == "help.getConfig" {
					return mediaDCConfig(2, mediaDCOption(2, "192.0.2.2", "media_only"), mediaDCOption(4, "192.0.2.4", "media_only"))
				}
				if q.Name == "auth.exportAuthorization" {
					exports.Add(1)
					return schema.Builtin().Encode(tl.Dynamic{Name: "auth.exportedAuthorization", Fields: map[string]any{"id": int64(19), "bytes": []byte("example")}})
				}
				originFile.Add(1)
				return nil, ErrParam
			}, nil)
			cfg := h.Config()
			otherKey := bytes.Repeat([]byte{0x49}, 256)
			makeMedia := func(isOther bool) *bootstrap.FakeServer {
				key := cfg.AuthKey
				if isOther {
					key = otherKey
				}
				srv, e := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: key, Salt: cfg.ServerSalt, Handler: func(q tl.Dynamic) ([]byte, error) {
					if q.Name != "upload.getFile" {
						t.Errorf("unexpected media method: %s", q.Name)
						return nil, ErrParam
					}
					if isOther {
						foreignMedia.Add(1)
						if imports.Load() != 1 {
							t.Error("use before import")
						}
					} else {
						homeMedia.Add(1)
					}
					if test.other && !isOther {
						return schema.Builtin().Encode(tl.Dynamic{Name: "rpc_error", Fields: map[string]any{"error_code": int32(303), "error_message": "FILE_MIGRATE_4"}})
					}
					off := int(q.Fields["offset"].(int64))
					limit := int(q.Fields["limit"].(int32))
					var b []byte
					if off < len(data) {
						b = data[off:min(len(data), off+limit)]
					}
					return schema.Builtin().Encode(tl.Dynamic{Name: "upload.file", Fields: map[string]any{"type": tl.Dynamic{Name: "storage.filePartial"}, "mtime": int32(0), "bytes": b}})
				}})
				if e != nil {
					t.Fatal(e)
				}
				t.Cleanup(func() { _ = srv.Close() })
				return srv
			}
			a, b := makeMedia(false), makeMedia(true)
			c, e := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: otherKey, Salt: cfg.ServerSalt, Handler: func(q tl.Dynamic) ([]byte, error) {
				if q.Name == "help.getConfig" {
					return bootstrap.FakeDefaultResult(q.Name)
				}
				if q.Name != "auth.importAuthorization" {
					return nil, ErrParam
				}
				imports.Add(1)
				u, _ := bootstrap.FakeDynamic("user", map[string]any{"id": int64(19)})
				v, _ := bootstrap.FakeDynamic("auth.authorization", map[string]any{"user": u})
				return schema.Builtin().Encode(v)
			}})
			if e != nil {
				t.Fatal(e)
			}
			defer c.Close()
			opts := TransferOptions{PartSize: 4096, UseMediaDC: true, ConnectionsPerDC: 3, InFlightPerConnection: 2, DCResolver: func(_ context.Context, v Config, dc int) (Config, error) {
				if dc != 4 {
					return Config{}, ErrParam
				}
				v.AuthKey = otherKey
				v.Endpoint = c.Addr()
				v.DC = 4
				return v, nil
			}, Dialer: func(ctx context.Context, v Config) (RPCSession, error) {
				switch {
				case v.Endpoint == "192.0.2.2:443" && v.mediaOnly:
					v.Endpoint = a.Addr()
				case v.Endpoint == "192.0.2.4:443" && v.mediaOnly:
					v.Endpoint = b.Addr()
				case v.Endpoint == c.Addr() && !v.mediaOnly:
				default:
					return nil, ErrParam
				}
				return Dial(ctx, v)
			}}
			loc, e := views.InputDocumentFileLocation(h.ActiveRegistry(), 1, 7, nil, "")
			if e != nil {
				t.Fatal(e)
			}
			got, r, e := TurboDownloadBytes(ctx, h, loc, int64(len(data)), opts)
			if e != nil || !bytes.Equal(got, data) || r.Size != int64(len(data)) || originFile.Load() != 0 {
				t.Fatal(r, e, len(got), originFile.Load())
			}
			want := int32(0)
			dc := 2
			if test.other {
				want = 1
				dc = 4
			}
			if r.DC != dc || exports.Load() != want || imports.Load() != want || homeMedia.Load() < 1 || (foreignMedia.Load() > 0) != test.other {
				t.Fatal(r, exports.Load(), imports.Load(), homeMedia.Load(), foreignMedia.Load())
			}
		})
	}
}

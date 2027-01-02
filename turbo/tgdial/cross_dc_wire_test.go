package tgdial

import (
	"bytes"
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func wireObject(name string, f map[string]any) ([]byte, error) {
	return schema.Builtin().Encode(tl.Dynamic{Name: name, Fields: f})
}
func registeredAuth() ([]byte, error) {
	return wireObject("auth.authorization", map[string]any{"flags": int32(0), "user": tl.Dynamic{Name: "userEmpty", Fields: map[string]any{"id": int64(33)}}})
}
func TestNativeFileCrossDCExportImportLifecycle(t *testing.T) {
	for _, mode := range []string{"ok", "empty_export", "incomplete_import"} {
		t.Run(mode, func(t *testing.T) {
			var exports, imports, saves, acquired atomic.Int32
			ticket := []byte("only-for-fake-5")
			c := fileHandler(t, func(q tl.Dynamic) ([]byte, error) {
				if q.Name == "auth.exportAuthorization" {
					exports.Add(1)
					if q.Fields["dc_id"] != int32(5) {
						t.Errorf("wrong target %v", q.Fields["dc_id"])
					}
					data := ticket
					if mode == "empty_export" {
						data = nil
					}
					return wireObject("auth.exportedAuthorization", map[string]any{"id": int64(91), "bytes": data})
				}
				return bootstrap.FakeDefaultResult(q.Name)
			}).connection
			key := bytes.Repeat([]byte{27}, 256)
			salt := [8]byte{9}
			target, e := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: key, Salt: salt, Handler: func(q tl.Dynamic) ([]byte, error) {
				switch q.Name {
				case "auth.importAuthorization":
					imports.Add(1)
					if q.Fields["id"] != int64(91) || !bytes.Equal(q.Fields["bytes"].([]byte), ticket) {
						t.Error("wrong exported data")
					}
					if mode == "incomplete_import" {
						return wireObject("auth.authorizationSignUpRequired", map[string]any{"flags": int32(0)})
					}
					return registeredAuth()
				case "upload.saveFilePart":
					saves.Add(1)
					return wireObject("boolTrue", nil)
				}
				return bootstrap.FakeDefaultResult(q.Name)
			}})
			if e != nil {
				t.Fatal(e)
			}
			t.Cleanup(func() { _ = target.Close() })
			d := New(c, 7, []byte("fixture"), map[int32]string{5: target.Addr()}, Options{SourceDC: 2})
			defer d.Close()
			var scratch []byte
			d.negotiate = func(ctx context.Context, ep string, tr client.Transport, test bool, dc int) (client.AuthKeyResult, error) {
				acquired.Add(1)
				if ep != target.Addr() || tr != client.Intermediate || test || dc != 5 {
					t.Fatal("wrong file negotiation route")
				}
				scratch = bytes.Clone(key)
				return client.AuthKeyResult{AuthKey: scratch, ServerSalt: salt}, nil
			}
			lane, e := d.DialFileDC(t.Context(), 5)
			if mode == "ok" {
				if e != nil || lane == nil {
					t.Fatal(e)
				}
				e = lane.SavePart(t.Context(), 55, 0, []byte("file"))
				_ = lane.Close()
				if e != nil || saves.Load() != 1 {
					t.Fatal(e, saves.Load())
				}
			} else if !errors.Is(e, client.ErrResultShape) || lane != nil {
				t.Fatalf("expected shape error; %v %v", lane, e)
			}
			if exports.Load() != 1 {
				t.Fatal(exports.Load())
			}
			want := int32(1)
			if mode == "empty_export" {
				want = 0
			}
			if imports.Load() != want || acquired.Load() != want {
				t.Fatal(imports.Load(), acquired.Load())
			}
			if len(scratch) > 0 && !bytes.Equal(scratch, make([]byte, len(scratch))) {
				t.Fatal("temporary negotiation buffer retained")
			}
			if e := c.PingContext(t.Context(), 59); e != nil {
				t.Fatal("source lost", e)
			}
		})
	}
}
func TestMigratedBotReusesHomeBridgeWhenDialingFileDC(t *testing.T) {
	var homeLogins, homeExports, targetImports, homeKeys, targetKeys, homeSaves, targetSaves atomic.Int32
	primary := fileHandler(t, func(q tl.Dynamic) ([]byte, error) {
		if q.Name == "auth.exportAuthorization" {
			return wireObject("rpc_error", map[string]any{"error_code": int32(303), "error_message": "USER_MIGRATE_4"})
		}
		return bootstrap.FakeDefaultResult(q.Name)
	}).connection
	kh, kt := bytes.Repeat([]byte{33}, 256), bytes.Repeat([]byte{44}, 256)
	salt := [8]byte{10}
	home, e := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: kh, Salt: salt, Handler: func(q tl.Dynamic) ([]byte, error) {
		switch q.Name {
		case "auth.importBotAuthorization":
			homeLogins.Add(1)
			if q.Fields["bot_auth_token"] != "fixture-token" {
				t.Error("wrong login fixture")
			}
			return registeredAuth()
		case "auth.exportAuthorization":
			homeExports.Add(1)
			if q.Fields["dc_id"] != int32(5) {
				t.Error("bad export DC")
			}
			return wireObject("auth.exportedAuthorization", map[string]any{"id": int64(33), "bytes": []byte("ticket")})
		case "upload.saveFilePart":
			homeSaves.Add(1)
			return wireObject("boolTrue", nil)
		}
		return bootstrap.FakeDefaultResult(q.Name)
	}})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = home.Close() })
	target, e := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: kt, Salt: salt, Handler: func(q tl.Dynamic) ([]byte, error) {
		switch q.Name {
		case "auth.importAuthorization":
			targetImports.Add(1)
			return registeredAuth()
		case "upload.saveFilePart":
			targetSaves.Add(1)
			return wireObject("boolTrue", nil)
		}
		return bootstrap.FakeDefaultResult(q.Name)
	}})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = target.Close() })
	d := New(primary, 7, []byte("fixture"), map[int32]string{4: home.Addr(), 5: target.Addr()}, Options{SourceDC: 2, BotToken: "fixture-token", TestDC: true})
	defer d.Close()
	d.negotiate = func(ctx context.Context, ep string, tr client.Transport, test bool, dc int) (client.AuthKeyResult, error) {
		if !test {
			t.Fatal("bot bridge or file key selected production instead of explicit test network")
		}
		key := kh
		if dc == 4 {
			homeKeys.Add(1)
		} else if dc == 5 {
			key = kt
			targetKeys.Add(1)
		} else {
			return client.AuthKeyResult{}, errors.New("unexpected DC")
		}
		return client.AuthKeyResult{AuthKey: bytes.Clone(key), ServerSalt: salt}, nil
	}
	done := make(chan error, 4)
	for i, dc := range []int32{4, 5, 4, 5} {
		go func() {
			l, e := d.DialFileDC(t.Context(), dc)
			if e == nil {
				e = l.SavePart(t.Context(), int64(90+i), 0, []byte("file"))
				_ = l.Close()
			}
			done <- e
		}()
	}
	for range 4 {
		if e := <-done; e != nil {
			t.Fatal(e)
		}
	}
	got := []int32{homeLogins.Load(), homeExports.Load(), targetImports.Load(), homeKeys.Load(), targetKeys.Load(), homeSaves.Load(), targetSaves.Load()}
	want := []int32{1, 2, 2, 1, 2, 2, 2}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("calls=%v want %v", got, want)
		}
	}
}

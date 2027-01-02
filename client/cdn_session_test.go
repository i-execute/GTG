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
	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/views"
)

func TestNativeCDNLaneStartsWithAnonymousFileRequest(t *testing.T) {
	for _, buffer := range []int{0, 1, 24} {
		t.Run(fmt.Sprint(buffer), func(t *testing.T) {
			var wrapped, calls atomic.Int32
			key := bytes.Repeat([]byte{0x64}, 256)
			srv, err := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: key,
				ObserveRequest: func(outer tl.Dynamic) {
					if outer.Name == "upload.getCdnFile" {
						if wrapped.Load() == 0 {
							t.Error("no initial layer envelope")
						}
						return
					}
					if outer.Name != "invokeWithLayer" || outer.Fields["layer"] != int32(schema.BuiltinLayer()) {
						t.Errorf("wrong envelope %s", outer.Name)
						return
					}
					init, ok := outer.Fields["query"].(tl.Dynamic)
					if !ok || init.Name != "initConnection" || init.Fields["api_id"] != int32(7) {
						t.Error("incorrect initialization")
						return
					}
					for _, k := range []string{"device_model", "system_version", "app_version"} {
						if init.Fields[k] != "n/a" {
							t.Errorf("private %s passed to CDN", k)
						}
					}
					if init.Fields["lang_code"] != "en" || init.Fields["system_lang_code"] != "en" {
						t.Error("source language passed to CDN")
					}
					q, ok := init.Fields["query"].(tl.Dynamic)
					if !ok || q.Name != "upload.getCdnFile" {
						t.Error("CDN initialized with non-file query")
					}
					wrapped.Add(1)
				}, Handler: func(req tl.Dynamic) ([]byte, error) {
					if req.Name != "upload.getCdnFile" {
						t.Errorf("disallowed method %s", req.Name)
						return nil, ErrParam
					}
					calls.Add(1)
					return schema.Builtin().Encode(tl.Dynamic{Name: "upload.cdnFile", Fields: map[string]any{"bytes": []byte{7}}})
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			defer srv.Close()
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			x, err := Dial(ctx, Config{Endpoint: srv.Addr(), Transport: Intermediate, AuthKey: key, APIID: 7, APIHash: []byte("synthetic"), DeviceModel: "private-device", SystemVersion: "private-os", AppVersion: "private-version", Language: "private-language", cdnOnly: true, UpdateBuffer: buffer})
			if err != nil {
				t.Fatal(err)
			}
			defer x.Close()
			q, err := views.UploadGetCdnFile(x.ActiveRegistry(), []byte("synthetic-token"), 0, 4096)
			if err != nil {
				t.Fatal(err)
			}
			get := func() {
				t.Helper()
				res, err := x.CallObject(ctx, q)
				if err != nil || res.Object() == nil {
					t.Fatalf("file RPC: %v", err)
				}
			}
			x.OnUpdate(func(*tlpack.Object) { t.Error("account update delivered by CDN") })
			get()
			if buffer > 0 {
				for range 4 {
					if err := srv.Push(callbackUpdate()); err != nil {
						t.Fatal(err)
					}
				}
			}
			get()
			other, _ := views.HelpGetConfig(x.ActiveRegistry())
			if _, err := x.CallObject(ctx, other); !errors.Is(err, ErrParam) {
				t.Fatalf("accepted unrelated RPC: %v", err)
			}
			if _, err := x.InvokeAny(ctx, "help.getConfig", nil); !errors.Is(err, ErrParam) {
				t.Fatalf("accepted dynamic RPC: %v", err)
			}
			if _, err := x.AuthorizeBot(ctx, []byte("not-a-token")); err == nil {
				t.Fatal("bot authorization on CDN")
			}
			if _, err := x.NextUpdate(ctx); !errors.Is(err, ErrUpdatesDisabled) {
				t.Fatalf("allowed update subscription: %v", err)
			}
			if err := x.SetSchema(schema.Builtin(), schema.BuiltinLayer()); err != nil {
				t.Fatal(err)
			}
			get()
			if wrapped.Load() != 2 || calls.Load() != 3 {
				t.Fatalf("layer setup=%d, file RPCs=%d", wrapped.Load(), calls.Load())
			}
		})
	}
}

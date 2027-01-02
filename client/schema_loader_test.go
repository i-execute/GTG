package client

import (
	"bytes"
	"context"
	"github.com/i-execute/GTG/internal/testschema"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

func TestDialLoadsOfflineSchemaAndInvokesFutureMethod(t *testing.T) {
	merged, _ := tomorrowSchemas(t)
	next := testschema.Next(t, "../schema")
	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "api.tl") {
			_, _ = w.Write(next.API)
		} else {
			_, _ = w.Write(next.MTProto)
		}
	}))
	t.Cleanup(httpServer.Close)
	store, err := schema.NewDesktop(schema.DesktopOptions{Dir: t.TempDir(), PrimaryBase: httpServer.URL, MirrorBase: httpServer.URL, ResolveCommit: func(context.Context, string) string { return "fixture" }})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	httpServer.Close() // Dial must use the cache without HTTP.
	loader, err := schema.NewLoader(schema.LoaderOptions{Mode: schema.ModeOffline, Store: store})
	if err != nil {
		t.Fatal(err)
	}
	key := bytes.Repeat([]byte{7}, 256)
	salt := [8]byte{9}
	server, err := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: key, Salt: salt})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	server.SetSchema(merged)
	server.SetHandler(func(req tl.Dynamic) ([]byte, error) {
		if req.Name == "messages.sendFuture" {
			return merged.Encode(tl.Dynamic{Name: "futureConfig", Fields: map[string]any{"expires": int32(123)}})
		}
		return bootstrap.FakeDefaultResult(req.Name)
	})
	config := Config{SchemaLoader: loader, Endpoint: server.Addr(), Transport: Intermediate, AuthKey: key, ServerSalt: salt, APIID: 123, APIHash: []byte("synthetic-hash"), DeviceModel: "test", SystemVersion: "test", AppVersion: "test", Language: "en"}
	x, err := Dial(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()
	if x.ActiveLayer() != next.Meta.Layer {
		t.Fatal("cache was not adopted")
	}
	peer, err := x.BuildObject("inputPeerSelf", nil)
	if err != nil {
		t.Fatal(err)
	}
	result, err := x.InvokeObject(context.Background(), "messages.sendFuture", map[string]tlpack.Value{"peer": tlpack.VObject(peer), "message": tlpack.VString("hello")})
	if err != nil {
		t.Fatal(err)
	}
	v, ok := result.At("expires")
	n, _ := v.Int32()
	if !ok || n != 123 {
		t.Fatal("future method did not decode")
	}
	if err := x.Close(); err != nil {
		t.Fatal(err)
	}
	managed, err := DialManaged(config, nil, RetryPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	defer managed.Close()
	result, err = managed.InvokeObject(context.Background(), "messages.sendFuture", map[string]tlpack.Value{"peer": tlpack.VObject(peer), "message": tlpack.VString("managed hello")})
	if err != nil {
		t.Fatal(err)
	}
	if result.Object().Plan().Name != "futureConfig" {
		t.Fatal("managed future response missing")
	}
	if _, err := managed.BuildObject("futureConfig", map[string]tlpack.Value{"expires": tlpack.VInt32(1)}); err != nil {
		t.Fatalf("managed builder uses stale registry: %v", err)
	}
}

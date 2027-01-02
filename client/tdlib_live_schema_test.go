package client

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

type liveSchemaTransport func(*http.Request) (*http.Response, error)

func (f liveSchemaTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRunningClientAdoptsRuntimeDefinedTDLibMethod(t *testing.T) {
	ctx := context.Background()
	key := bytes.Repeat([]byte{9}, 256)
	salt := [8]byte{17}
	server, e := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: key, Salt: salt})
	if e != nil {
		t.Fatal(e)
	}
	defer server.Close()
	x, e := Dial(ctx, Config{Endpoint: server.Addr(), Transport: Intermediate, AuthKey: key, ServerSalt: salt, APIID: 123, APIHash: []byte("synthetic"), DeviceModel: "test", SystemVersion: "test", AppVersion: "test", Language: "en", skipSchemaRefresh: true})
	if e != nil {
		t.Fatal(e)
	}
	defer x.Close()
	original := x.ActiveSnapshot()
	saltName := sha256.Sum256([]byte(t.TempDir()))
	suffix := fmt.Sprintf("%x", saltName[:4])
	ctor := "runtimePacket" + suffix
	method := "messages.echo" + suffix
	if _, ok := original.Schema.Declaration(method); ok {
		t.Fatal("method unexpectedly already compiled")
	}
	api, e := os.ReadFile("../schema/builtin_api.tl")
	if e != nil {
		t.Fatal(e)
	}
	mt, e := os.ReadFile("../schema/builtin_mtproto.tl")
	if e != nil {
		t.Fatal(e)
	}
	next := original.Layer + 1
	api = bytes.ReplaceAll(api, []byte(fmt.Sprintf("// LAYER %d", original.Layer)), nil)
	// A removed application method must not be reintroduced by the old fallback.
	old := "help.getNearestDc"
	var retained []string
	for _, line := range strings.Split(string(api), "\n") {
		if !strings.HasPrefix(line, old+"#") {
			retained = append(retained, line)
		}
	}
	api = []byte(strings.Join(retained, "\n"))
	api = append(api, fmt.Sprintf("\n---types---\n%s#7511ab01 flags:# (id mirror:long) note:flags.0?string tags:Vector<string> = RuntimePacket;\n---functions---\n%s#7511ab02 packet:RuntimePacket = RuntimePacket;\n", ctor, method)...)
	var fetches atomic.Int32
	makeLoader := func(rev string, api []byte) (*schema.Loader, *schema.DesktopStore) {
		loaderStore, e := schema.NewTDLib(schema.TDLibOptions{Dir: t.TempDir(), Revision: rev, Client: &http.Client{Transport: liveSchemaTransport(func(r *http.Request) (*http.Response, error) {
			fetches.Add(1)
			var b []byte
			if !strings.Contains(r.URL.Path, "/"+rev+"/") {
				return nil, fmt.Errorf("unpinned path %s", r.URL.Path)
			}
			switch {
			case strings.HasSuffix(r.URL.Path, "Version.h"):
				b = []byte(fmt.Sprintf("constexpr int32 MTPROTO_LAYER = %d;", next))
			case strings.HasSuffix(r.URL.Path, "/telegram_api.tl"):
				b = api
			case strings.HasSuffix(r.URL.Path, "/mtproto_api.tl"):
				b = mt
			default:
				return nil, fmt.Errorf("unexpected: %s", r.URL.Path)
			}
			return &http.Response{Request: r, StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(b))}, nil
		})}})
		if e != nil {
			t.Fatal(e)
		}
		loader, e := schema.NewLoader(schema.LoaderOptions{Mode: schema.ModeTrack, Store: loaderStore})
		if e != nil {
			t.Fatal(e)
		}
		return loader, loaderStore
	}
	loader, loaderStore := makeLoader("1111222233334444555566667777888899990000", api)
	if e != nil {
		t.Fatal(e)
	}
	a, e := loader.Apply(ctx, x)
	if e != nil || a.Layer != next || len(a.Report.Warnings) != 0 {
		t.Fatalf("candidate: %+v %v", a, e)
	}
	if _, ok := x.ActiveSchema().Declaration(old); ok {
		t.Fatal("obsolete RPC survived schema replacement")
	}
	if _, ok := original.Schema.Declaration(ctor); ok {
		t.Fatal("old snapshot mutated")
	}
	server.SetSchema(a.Schema)
	const id = int64(9007199254740993)
	var calls atomic.Int32
	server.SetHandler(func(req tl.Dynamic) ([]byte, error) {
		if req.Name != method {
			return bootstrap.FakeDefaultResult(req.Name)
		}
		v, ok := req.Fields["packet"].(tl.Dynamic)
		if !ok || v.Name != ctor || v.Fields["id"] != id || v.Fields["mirror"] != -id || v.Fields["note"] != "new" {
			return nil, fmt.Errorf("incorrect request: %#v", req)
		}
		calls.Add(1)
		return a.Schema.Encode(v)
	})
	out, e := x.InvokeAny(ctx, method, Params{"packet": map[string]any{"_": ctor, "id": id, "mirror": -id, "note": "new", "tags": []string{"one", "two"}}})
	if e != nil {
		t.Fatal(e)
	}
	v, ok := out.At("id")
	n, _ := v.Int64()
	if !ok || n != id || out.Object().Plan().Name != ctor || calls.Load() != 1 || fetches.Load() != 3 {
		t.Fatal("runtime RPC result not decoded correctly")
	}
	off, e := schema.Resolve(ctx, schema.ResolveOptions{Mode: schema.ModeOffline, Store: loaderStore})
	if e != nil || off.Layer != next || fetches.Load() != 3 {
		t.Fatalf("offline restart: %v; requests=%d", e, fetches.Load())
	}
	if _, ok := off.Registry.PlanByName(method); !ok {
		t.Fatal("could not restore new RPC")
	}
	hotMethod := method + "Patched"
	hotBytes := bytes.Replace(api, []byte("note:flags.0?string tags:Vector<string> = RuntimePacket;"), []byte("note:flags.0?string mark:flags.1?long tags:Vector<string> = RuntimePacket;"), 1)
	hotBytes = append(hotBytes, fmt.Sprintf("\n---functions---\n%s#7511ab03 packet:RuntimePacket = RuntimePacket;\n", hotMethod)...)
	second, _ := makeLoader("2222333344445555666677778888999900001111", hotBytes)
	b, e := second.Apply(ctx, x)
	if e != nil {
		t.Fatal(e)
	}
	if _, ok := x.ActiveRegistry().PlanByName(hotMethod); !ok || b.Registry == a.Registry {
		t.Fatalf("same-layer TDLib revision not installed: %s warnings=%v", b.Report.Source, b.Report.Warnings)
	}
	server.SetSchema(b.Schema)
	server.SetHandler(func(req tl.Dynamic) ([]byte, error) {
		if req.Name != hotMethod {
			return bootstrap.FakeDefaultResult(req.Name)
		}
		obj, ok := req.Fields["packet"].(tl.Dynamic)
		if !ok || obj.Fields["mark"] != id || obj.Fields["mirror"] != -id {
			return nil, fmt.Errorf("updated field missing: %#v", req)
		}
		return b.Schema.Encode(obj)
	})
	out, e = x.InvokeAny(ctx, hotMethod, Params{"packet": map[string]any{"_": ctor, "id": id, "mirror": -id, "mark": id, "tags": []string{"new"}}})
	if e != nil {
		t.Fatal(e)
	}
	mark, ok := out.At("mark")
	actual, _ := mark.Int64()
	if !ok || actual != id {
		t.Fatal("same-layer reply lost evolved optional field")
	}
	before := x.ActiveSnapshot()
	if _, e = loader.Apply(ctx, x); e != nil {
		t.Fatal(e)
	}
	after := x.ActiveSnapshot()
	if after.Registry != before.Registry || after.Epoch != before.Epoch {
		t.Fatal("old cached revision displaced newer same-layer hotfix")
	}
	native := new(Client)
	m := &Managed{session: native}
	for _, l := range []*schema.Loader{loader, second} {
		if _, err := l.Apply(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	if m.currentSnapshot().revision.commit != native.currentSnapshot().revision.commit || m.ActiveRegistry() != native.ActiveRegistry() {
		t.Fatal("managed/native revision diverged")
	}
	if _, ok := m.ActiveRegistry().PlanByName(hotMethod); !ok {
		t.Fatal("managed client missed same-layer patch")
	}
	copy := m.ActiveSnapshot()
	copy.Epoch = 999
	copy.Layer = 1
	copy.Schema = nil
	copy.Registry = nil
	copy = native.ActiveSnapshot()
	copy.Epoch = 999
	copy.Layer = 1
	copy.Schema = nil
	copy.Registry = nil
	if m.ActiveSnapshot().Epoch == 999 || native.ActiveSnapshot().Epoch == 999 || native.ActiveLayer() != next || m.ActiveLayer() != next {
		t.Fatal("callers can mutate the published registration")
	}
	for _, target := range []schema.Target{m, native} {
		if _, err := loader.Apply(ctx, target); err != nil {
			t.Fatal(err)
		}
	}
	if _, ok := native.ActiveRegistry().PlanByName(hotMethod); !ok {
		t.Fatal("old loader displaced native registry")
	}
	if e = m.SetSchema(a.Schema, a.Layer); e != nil {
		t.Fatal(e)
	}
	if _, e = second.Apply(ctx, m); e != nil {
		t.Fatal(e)
	}
	if _, ok := m.ActiveRegistry().PlanByName(hotMethod); ok {
		t.Fatal("automatic same-layer hotfix displaced manual choice")
	}

	busy := new(Client)
	busy.mu.Lock()
	deadline, stop := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer stop()
	pending := make(chan error, 1)
	go func() { _, e := second.Apply(deadline, busy); pending <- e }()
	select {
	case e := <-pending:
		busy.mu.Unlock()
		if !errors.Is(e, context.DeadlineExceeded) {
			t.Fatalf("busy client: %v", e)
		}
	case <-time.After(500 * time.Millisecond):
		busy.mu.Unlock()
		<-pending
		t.Fatal("canceled refresh waited on active session")
	}
	if busy.ActiveSnapshot().Epoch != 0 {
		t.Fatal("expired refresh replaced active client registry")
	}

}

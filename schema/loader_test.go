package schema

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/i-execute/GTG/tl"
)

type loaderTarget struct {
	schema *tl.Schema
	layer  int
	reject error
}

func (t *loaderTarget) SetSchema(s *tl.Schema, layer int) error {
	if t.reject != nil {
		return t.reject
	}
	t.schema, t.layer = s, layer
	return nil
}

func TestLoaderTrackRejectsBadCandidateWithoutReplacingCache(t *testing.T) {
	first := fixtureBundle(BuiltinLayer()+1, append(baseFixtureDecls(), fixtureDecl{name: "loaderFuture", fields: "value:long", result: "LoaderResult"}))
	var content atomic.Value
	content.Store(first)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := content.Load().(DesktopBundle)
		if strings.HasSuffix(r.URL.Path, "api.tl") {
			_, _ = w.Write(b.API)
		} else {
			_, _ = w.Write(b.MTProto)
		}
	}))
	defer server.Close()
	store, err := NewDesktop(DesktopOptions{Dir: t.TempDir(), PrimaryBase: server.URL, MirrorBase: server.URL, ResolveCommit: func(context.Context, string) string { return "fixture" }})
	if err != nil {
		t.Fatal(err)
	}
	opts := fixtureOptions()
	opts.SkipTDLib = true
	loader, err := NewLoader(LoaderOptions{Store: store, Validation: opts})
	if err != nil {
		t.Fatal(err)
	}
	target := &loaderTarget{}
	accepted, err := loader.Apply(context.Background(), target)
	if err != nil {
		t.Fatal(err)
	}
	if target.layer != first.Meta.Layer {
		t.Fatalf("layer=%d warnings=%v", target.layer, accepted.Report.Warnings)
	}
	if _, ok := target.schema.Declaration("loaderFuture"); !ok {
		t.Fatal("new constructor missing")
	}
	old, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	bad := first
	bad.API = []byte("// LAYER 999\n---types---\ninvalid schema\n")
	content.Store(bad)
	accepted, err = loader.Apply(context.Background(), target)
	if err != nil {
		t.Fatal(err)
	}
	if accepted.Layer != first.Meta.Layer || len(accepted.Report.Warnings) == 0 {
		t.Fatal("invalid candidate did not fall back explicitly")
	}
	cache, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(old.API, cache.API) {
		t.Fatal("invalid candidate replaced cache")
	}
	// Syntactically parsed input must also satisfy the flag-word contract.
	bad = first
	bad.API = append(append([]byte(nil), first.API...), []byte("\nloaderInvalid#11223340 future:flags.0?string = LoaderResult;\n")...)
	content.Store(bad)
	accepted, err = loader.Apply(context.Background(), target)
	if err != nil || accepted.Layer != first.Meta.Layer || len(accepted.Report.Warnings) == 0 {
		t.Fatal("malformed flags did not keep the accepted schema", err)
	}
	cache, err = store.Load()
	if err != nil || !bytes.Equal(old.API, cache.API) {
		t.Fatal("malformed flags replaced cache", err)
	}
	next := fixtureBundle(first.Meta.Layer+1, append(baseFixtureDecls(), fixtureDecl{name: "loaderNext", result: "LoaderResult"}))
	content.Store(next)
	want := errors.New("target rejected")
	target.reject = want
	if _, err = loader.Apply(context.Background(), target); !errors.Is(err, want) {
		t.Fatal(err)
	}
	cache, err = store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(old.API, cache.API) || loader.Current().Layer != first.Meta.Layer {
		t.Fatal("target rejection published candidate")
	}
}

func TestResolveTrackDoesNotCorruptCacheOnInvalidCandidate(t *testing.T) {
	first := fixtureBundle(BuiltinLayer()+1, append(baseFixtureDecls(), fixtureDecl{name: "resolveGood", fields: "value:long", result: "ResolveResult"}))
	var content atomic.Value
	content.Store(first)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := content.Load().(DesktopBundle)
		if strings.HasSuffix(r.URL.Path, "api.tl") {
			_, _ = w.Write(b.API)
		} else {
			_, _ = w.Write(b.MTProto)
		}
	}))
	defer server.Close()
	store, err := NewDesktop(DesktopOptions{Dir: t.TempDir(), PrimaryBase: server.URL, MirrorBase: server.URL, ResolveCommit: func(context.Context, string) string { return "fixture" }})
	if err != nil {
		t.Fatal(err)
	}
	vopts := fixtureOptions()
	vopts.SkipTDLib = true
	acc, err := Resolve(context.Background(), ResolveOptions{Mode: ModeTrack, Store: store, Validate: vopts, Fallback: true})
	if err != nil || acc.Layer != first.Meta.Layer {
		t.Fatalf("initial resolve failed: acc=%v err=%v", acc, err)
	}
	before, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	// Replace upstream with broken TL that still has a LAYER header.
	bad := first
	bad.API = []byte("// LAYER 999\n---types---\ninvalid schema\n")
	content.Store(bad)
	acc2, err := Resolve(context.Background(), ResolveOptions{Mode: ModeTrack, Store: store, Validate: vopts, Fallback: true})
	if err != nil {
		t.Fatal(err)
	}
	if acc2.Layer != first.Meta.Layer {
		t.Fatalf("expected fallback to cached layer %d, got %d", first.Meta.Layer, acc2.Layer)
	}
	after, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before.API, after.API) {
		t.Fatal("invalid candidate corrupted on-disk cache during Resolve")
	}
}

func TestLoaderOfflineDoesNotCrossCheckNetwork(t *testing.T) {
	store, err := NewDesktop(DesktopOptions{Dir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	bundle := fixtureBundle(BuiltinLayer()+1, baseFixtureDecls())
	for _, name := range []string{"api.tl", "mtproto.tl"} {
		data := bundle.File(name)
		sum := sha256.Sum256(data)
		bundle.Meta.Files[name] = DesktopFileMeta{SHA256: hex.EncodeToString(sum[:]), Size: int64(len(data))}
	}
	if err = store.Restore(bundle); err != nil {
		t.Fatal(err)
	}
	opts := fixtureOptions()
	opts.TDLibLayer = func(context.Context) (int, error) { t.Error("offline TDLib HTTP attempted"); return 0, ErrValidate }
	loader, err := NewLoader(LoaderOptions{Mode: ModeOffline, Store: store, Validation: opts})
	if err != nil {
		t.Fatal(err)
	}
	target := &loaderTarget{}
	accepted, err := loader.Apply(context.Background(), target)
	if err != nil {
		t.Fatal(err)
	}
	if accepted.Layer != bundle.Meta.Layer || accepted.Report.TDLibChecked {
		t.Fatal("offline cache not adopted")
	}
	accepted.Layer = 1
	accepted.Meta.Files["test"] = DesktopFileMeta{}
	if loader.Current().Layer != bundle.Meta.Layer {
		t.Fatal("caller mutated loader state")
	}
	if _, ok := loader.Current().Meta.Files["test"]; ok {
		t.Fatal("caller mutated loader metadata")
	}
}

func TestLoaderPinnedAndCancelled(t *testing.T) {
	loader, err := NewLoader(LoaderOptions{Mode: ModePinned})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = loader.Apply(ctx, &loaderTarget{}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	accepted, err := loader.Apply(context.Background(), &loaderTarget{})
	if err != nil {
		t.Fatal(err)
	}
	if accepted.Layer != BuiltinLayer() {
		t.Fatal("pinned layer changed")
	}
}

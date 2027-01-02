package schema

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func lockedTDLibBundle(t testing.TB) DesktopBundle {
	t.Helper()
	read := func(name string) []byte {
		t.Helper()
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	var lock TDLibSourceLock
	if err := json.Unmarshal(read("runtime.lock.json"), &lock); err != nil {
		t.Fatal(err)
	}
	api, mt := read("builtin_api.tl"), read("builtin_mtproto.tl")
	meta := DesktopMeta{Source: lock.Source, Commit: lock.Commit, Layer: lock.Layer, FetchedAt: time.Unix(1, 0).UTC(), Files: map[string]DesktopFileMeta{
		"api.tl": tdlibInfo(lock.Files["telegram_api.tl"].URL, api), "telegram_api.tl": lock.Files["telegram_api.tl"], "mtproto.tl": lock.Files["mtproto_api.tl"], "Version.h": lock.Files["Version.h"],
	}}
	return DesktopBundle{API: api, MTProto: mt, Meta: meta}
}

func TestTDLibValidateNormalizedBodyIdentity(t *testing.T) {
	b := lockedTDLibBundle(t)
	f := b.Meta.Files["api.tl"]
	f.SHA256 = strings.Repeat("0", 64)
	b.Meta.Files["api.tl"] = f
	if _, _, err := Validate(context.Background(), b, ValidateOptions{}); err == nil {
		t.Fatal("accepted incorrect digest of normalized API bytes")
	}
}

func TestTDLibWarmOfflineReapply(t *testing.T) {
	b := lockedTDLibBundle(t)
	s, e := NewTDLib(TDLibOptions{Dir: t.TempDir()})
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Restore(b); e != nil {
		t.Fatal(e)
	}
	l, e := NewLoader(LoaderOptions{Mode: ModeOffline, Store: s})
	if e != nil {
		t.Fatal(e)
	}
	target := &loaderTarget{}
	first, e := l.Apply(t.Context(), target)
	if e != nil || first.Meta.Commit != b.Meta.Commit {
		t.Fatalf("first: %v %v", first, e)
	}
	b.Meta.FetchedAt = b.Meta.FetchedAt.Add(time.Minute)
	if e = s.Restore(b); e != nil {
		t.Fatal(e)
	}
	next, e := l.Apply(t.Context(), target)
	if e != nil || first.Schema != next.Schema || first.Registry != next.Registry || first.Report.Declarations != next.Report.Declarations {
		t.Fatal("warm schema/registry not reused", e)
	}
	if !l.Current().Meta.FetchedAt.Equal(b.Meta.FetchedAt) {
		t.Error("Loader.Current lost updated observation time for identical schema")
	}
	b.API = append([]byte(nil), b.API...)
	b.API[len(b.API)-10] ^= 1
	if _, e = l.validate(t.Context(), b, true); e == nil {
		t.Error("accepted changed API body with unchanged metadata")
	}
}

func BenchmarkTDLibWarmOfflineApply(b *testing.B) {
	bundle := lockedTDLibBundle(b)
	store, err := NewTDLib(TDLibOptions{Dir: b.TempDir()})
	if err != nil {
		b.Fatal(err)
	}
	if err = store.Restore(bundle); err != nil {
		b.Fatal(err)
	}
	loader, err := NewLoader(LoaderOptions{Mode: ModeOffline, Store: store})
	if err != nil {
		b.Fatal(err)
	}
	t := &loaderTarget{}
	initial, err := loader.Apply(b.Context(), t)
	if err != nil || initial.Meta.Commit != bundle.Meta.Commit {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		a, err := loader.Apply(b.Context(), t)
		if err != nil || a.Registry != initial.Registry || len(a.Report.Warnings) != 0 {
			b.Fatalf("%v %v", a.Report, err)
		}
	}
}

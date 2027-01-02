package schema

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOverlappingTDLibTrackersKeepNewestCache(t *testing.T) {
	dir := t.TempDir()
	startOld, releaseOld := make(chan struct{}), make(chan struct{})
	oldRev, newRev := strings.Repeat("a", 40), strings.Repeat("b", 40)
	store := func(rev string, observed int64) *DesktopStore {
		s, e := NewTDLib(TDLibOptions{Dir: dir, Revision: rev, Client: &http.Client{Transport: schemaTransport(func(r *http.Request) (*http.Response, error) {
			var body string
			switch {
			case strings.HasSuffix(r.URL.Path, "Version.h"):
				body = "constexpr int32 MTPROTO_LAYER = 42;"
				if rev == oldRev {
					close(startOld)
					<-releaseOld
				}
			case strings.HasSuffix(r.URL.Path, "telegram_api.tl"):
				body = testTDLibRawAPI + "\n// snapshot " + rev
			case strings.HasSuffix(r.URL.Path, "mtproto_api.tl"):
				body = testMTPROTO
			default:
				return nil, fmt.Errorf("unexpected request %s", r.URL.Path)
			}
			return &http.Response{Request: r, StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
		})}})
		if e != nil {
			t.Fatal(e)
		}
		s.now = func() time.Time { return time.Unix(observed, 0) }
		return s
	}
	old, newer := store(oldRev, 10), store(newRev, 20)
	pending := make(chan error, 1)
	go func() { _, e := old.Fetch(context.Background()); pending <- e }()
	<-startOld
	_, newErr := newer.Fetch(context.Background())
	close(releaseOld)
	oldErr := <-pending
	if newErr != nil {
		t.Fatal(newErr)
	}
	restarted, e := NewTDLib(TDLibOptions{Dir: dir})
	if e != nil {
		t.Fatal(e)
	}
	b, e := restarted.Load()
	if e != nil || b.Meta.Commit != newRev {
		t.Fatalf("older concurrent request replaced the newest persisted revision: got %s, old error %v, load error %v", b.Meta.Commit, oldErr, e)
	}
	if !errors.Is(oldErr, ErrStaleCache) {
		t.Fatal("obsolete fetch reported publication")
	}
}

func sourceFixtureStore(t *testing.T, dir, revision string, layer int, stamp int64, tag string) *DesktopStore {
	t.Helper()
	s, e := NewTDLib(TDLibOptions{Dir: dir, Revision: revision, Client: &http.Client{Transport: schemaTransport(func(r *http.Request) (*http.Response, error) {
		name := filepath.Base(r.URL.Path)
		var body string
		switch name {
		case "Version.h":
			body = fmt.Sprintf("constexpr int32 MTPROTO_LAYER = %d;", layer)
		case "telegram_api.tl":
			body = "boolFalse#bc799737 = Bool;\n"
		case "mtproto_api.tl":
			body = "boolTrue#997275b5 = Bool;\n// " + tag
		default:
			return nil, fmt.Errorf("unexpected file %s", name)
		}
		return &http.Response{Request: r, StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})}})
	if e != nil {
		t.Fatal(e)
	}
	s.now = func() time.Time { return time.Unix(stamp, 0) }
	return s
}
func TestTDLibCacheRevisionConflictAndExplicitDowngrade(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	a, b := strings.Repeat("a", 40), strings.Repeat("b", 40)
	newer := sourceFixtureStore(t, dir, b, 43, 20, "new")
	if _, e := newer.Fetch(ctx); e != nil {
		t.Fatal(e)
	}
	otherContent := sourceFixtureStore(t, t.TempDir(), b, 43, 50, "different")
	differentBundle, e := otherContent.FetchCandidate(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if e = newer.restore(ctx, differentBundle, true, true); !errors.Is(e, ErrStaleCache) {
		t.Fatalf("same commit with changed MTProto file returned %v", e)
	}
	older := sourceFixtureStore(t, dir, a, 42, 30, "old")
	// Baselines here intentionally match this small independent offline fixture.
	opts := ResolveOptions{Mode: ModeTrack, Store: older, Validate: ValidateOptions{BuiltinLayer: 1, BuiltinDecls: 2, MinDeclarations: 1, MinCRCRatio: 0.9}}
	if _, e = Resolve(ctx, opts); !errors.Is(e, ErrStaleCache) {
		t.Fatalf("unrequested older revision accepted: %v", e)
	}
	opts.Fallback = true
	acc, e := Resolve(ctx, opts)
	if e != nil || acc.Meta.Commit != b || len(acc.Report.Warnings) == 0 {
		t.Fatalf("stale Resolve fallback: %v %+v", e, acc)
	}
	opts.Fallback = false
	opts.AllowLower = true
	acc, e = TrackAndPersist(ctx, opts)
	if e != nil || acc.Meta.Commit != a {
		t.Fatalf("explicit downgrade failed: %v", e)
	}
	if _, e = newer.Fetch(ctx); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(dir, "mtproto.tl"), []byte("corrupt"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = older.Fetch(ctx); e != nil {
		t.Fatalf("corrupt newer cache blocked valid repair: %v", e)
	}
	out, e := older.Load()
	if e != nil || out.Meta.Commit != a {
		t.Fatalf("repair not recoverable offline: %v", e)
	}
}

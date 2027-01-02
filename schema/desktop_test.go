package schema

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const testAPITL = "// LAYER 42\n---types---\nboolFalse#bc799737 = Bool;\n---functions---\nhelp.getConfig#e9f2f11 = Config;\n"

const testMTPROTO = "---types---\nresPQ#05162463 nonce:int128 = ResPQ;\n"

type desktopFixture struct {
	server   *httptest.Server
	store    *DesktopStore
	dir      string
	requests map[string]int
	etags    map[string]string
}

func newDesktopFixture(t *testing.T, api, mtproto string, primary http.Handler, mirror http.Handler) *desktopFixture {
	t.Helper()
	fixture := &desktopFixture{requests: map[string]int{}, etags: map[string]string{}}
	handler := http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch {
		case strings.HasPrefix(request.URL.Path, "/primary/"):
			fixture.requests["primary"+request.URL.Path[len("/primary"):]]++
			if primary == nil {
				http.NotFound(writer, request)
				return
			}
			primary.ServeHTTP(writer, request)
		case strings.HasPrefix(request.URL.Path, "/mirror/"):
			fixture.requests["mirror"+request.URL.Path[len("/mirror"):]]++
			if mirror == nil {
				http.NotFound(writer, request)
				return
			}
			mirror.ServeHTTP(writer, request)
		default:
			http.NotFound(writer, request)
		}
	})
	fixture.server = httptest.NewServer(handler)
	t.Cleanup(fixture.server.Close)

	dir := t.TempDir()
	fixture.dir = dir
	store, err := NewDesktop(DesktopOptions{
		Dir:           dir,
		Client:        &http.Client{Timeout: 5 * time.Second},
		PrimaryBase:   fixture.server.URL + "/primary",
		MirrorBase:    fixture.server.URL + "/mirror",
		CommitURL:     fixture.server.URL + "/commits",
		ResolveCommit: func(ctx context.Context, location string) string { return "commit-fixed" },
		Now:           func() time.Time { return time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC) },
	})
	if err != nil {
		t.Fatalf("new desktop store: %v", err)
	}
	fixture.store = store
	return fixture
}

func serveSchema(api, mtproto string, etag bool) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch {
		case strings.HasSuffix(request.URL.Path, "/api.tl"):
			if etag {
				writer.Header().Set("ETag", `"api-etag"`)
				if request.Header.Get("If-None-Match") == `"api-etag"` {
					writer.WriteHeader(http.StatusNotModified)
					return
				}
			}
			writer.Write([]byte(api))
		case strings.HasSuffix(request.URL.Path, "/mtproto.tl"):
			if etag {
				writer.Header().Set("ETag", `"mt-etag"`)
				if request.Header.Get("If-None-Match") == `"mt-etag"` {
					writer.WriteHeader(http.StatusNotModified)
					return
				}
			}
			writer.Write([]byte(mtproto))
		default:
			http.NotFound(writer, request)
		}
	})
}

func TestDesktopFetchAndLoadRoundtrip(t *testing.T) {
	fixture := newDesktopFixture(t, testAPITL, testMTPROTO, serveSchema(testAPITL, testMTPROTO, true), nil)
	bundle, err := fixture.store.Fetch(context.Background())
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if bundle.Meta.Layer != 42 {
		t.Fatalf("layer = %d, want 42", bundle.Meta.Layer)
	}
	if bundle.Meta.Source != "primary" {
		t.Fatalf("source = %q, want primary", bundle.Meta.Source)
	}
	if bundle.Meta.Commit != "commit-fixed" {
		t.Fatalf("commit = %q", bundle.Meta.Commit)
	}
	if bundle.Meta.FetchedAt.Year() != 2026 {
		t.Fatalf("fetched_at = %v", bundle.Meta.FetchedAt)
	}
	if bundle.Meta.Files["api.tl"].ETag != `"api-etag"` {
		t.Fatalf("etag = %q", bundle.Meta.Files["api.tl"].ETag)
	}
	loaded, err := fixture.store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.Meta.Layer != 42 || string(loaded.API) != testAPITL || string(loaded.MTProto) != testMTPROTO {
		t.Fatalf("loaded bundle mismatch: layer=%d", loaded.Meta.Layer)
	}
	again, err := fixture.store.Fetch(context.Background())
	if err != nil {
		t.Fatalf("second fetch: %v", err)
	}
	if again.Meta.Layer != 42 || again.Meta.Source != "primary" {
		t.Fatalf("conditional refetch mismatch: %+v", again.Meta)
	}
}

func TestDesktopMirrorFallback(t *testing.T) {
	failing := http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		http.Error(writer, "down", http.StatusInternalServerError)
	})
	fixture := newDesktopFixture(t, testAPITL, testMTPROTO, failing, serveSchema(testAPITL, testMTPROTO, false))
	bundle, err := fixture.store.Fetch(context.Background())
	if err != nil {
		t.Fatalf("fetch via mirror: %v", err)
	}
	if bundle.Meta.Source != "mirror" {
		t.Fatalf("source = %q, want mirror", bundle.Meta.Source)
	}
	if bundle.Meta.Layer != 42 {
		t.Fatalf("layer = %d", bundle.Meta.Layer)
	}
}

func TestDesktopRejectsOversizedResponse(t *testing.T) {
	fixture := newDesktopFixture(t, testAPITL, testMTPROTO, serveSchema(testAPITL, testMTPROTO, false), nil)
	fixture.store.maxBytes = 16
	if _, err := fixture.store.Fetch(context.Background()); err == nil {
		t.Fatal("expected size error")
	}
	if _, err := fixture.store.Load(); err == nil {
		t.Fatal("expected load error without cache")
	}
}

func TestDesktopRejectsMissingLayer(t *testing.T) {
	bad := "no marker here\n---types---\nboolFalse#bc799737 = Bool;\n"
	fixture := newDesktopFixture(t, bad, testMTPROTO, serveSchema(bad, testMTPROTO, false), nil)
	_, err := fixture.store.Fetch(context.Background())
	if err == nil {
		t.Fatal("expected layer error")
	}
	if !errors.Is(err, ErrDesktop) {
		t.Fatalf("error = %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(fixture.dir, "meta.json")); statErr == nil {
		t.Fatal("cache must not be written on layer failure")
	}
}

func TestDesktopLoadDetectsTamper(t *testing.T) {
	fixture := newDesktopFixture(t, testAPITL, testMTPROTO, serveSchema(testAPITL, testMTPROTO, false), nil)
	if _, err := fixture.store.Fetch(context.Background()); err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if err := os.WriteFile(filepath.Join(fixture.dir, "api.tl"), []byte("tampered"), 0o644); err != nil {
		t.Fatalf("tamper: %v", err)
	}
	if _, err := fixture.store.Load(); err == nil {
		t.Fatal("expected digest mismatch")
	}
}

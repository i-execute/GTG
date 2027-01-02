package schema

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDesktopAcceptedDataMatchesCacheMetadata(t *testing.T) {
	f := newDesktopFixture(t, testAPITL, testMTPROTO, serveSchema(testAPITL, testMTPROTO, false), nil)
	b, err := f.store.Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	bad := b
	bad.Meta.Layer++
	if err = f.store.Restore(bad); !errors.Is(err, ErrDesktop) {
		t.Fatalf("restored mislabeled layer: %v", err)
	}
	loaded, err := f.store.Load()
	if err != nil || loaded.Meta.Layer != 42 {
		t.Fatalf("old cache changed: %+v %v", loaded.Meta, err)
	}
	m := b.Meta
	m.Layer++
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(f.dir, "meta.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = f.store.Load(); !errors.Is(err, ErrDesktop) {
		t.Fatalf("loaded layer not present in api.tl: %v", err)
	}
	if err = f.store.Restore(b); err != nil {
		t.Fatal(err)
	}
	f.store.maxBytes = 16
	if _, err = f.store.Load(); !errors.Is(err, ErrDesktop) {
		t.Fatalf("ignored file limit in offline mode: %v", err)
	}
}

func TestCommitResolverRespectsConfiguredClientAndURL(t *testing.T) {
	const revision = "0123456789abcdef0123456789abcdef01234567"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api.tl":
			w.Write([]byte(testAPITL))
		case "/mtproto.tl":
			w.Write([]byte(testMTPROTO))
		case "/metadata":
			w.Write([]byte(`[{"sha":"` + revision + `"}]`))
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	store, err := NewDesktop(DesktopOptions{Dir: t.TempDir(), Client: srv.Client(), PrimaryBase: srv.URL, MirrorBase: srv.URL, CommitURL: srv.URL + "/metadata"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := store.FetchCandidate(context.Background())
	if err != nil || b.Meta.Commit != revision {
		t.Fatalf("got %+v %v", b.Meta, err)
	}
}

func TestCRCCountsAllDesktopForms(t *testing.T) {
	check := func(s string, n int) {
		t.Helper()
		r := CheckCRC([]byte(s))
		if r.Total != n || r.Matches != n {
			t.Fatalf("wanted %d declarations, got %+v", n, r)
		}
	}
	check("storage.fileJpeg#7efe0e = storage.FileType;\nupload.saveFilePart#b304a621 file_id:long file_part:int bytes:bytes = Bool;\ninputMediaUploadedPhoto#7d8375da flags:# spoiler:flags.2?true live_photo:flags.3?true file:InputFile stickers:flags.0?Vector<InputDocument> ttl_seconds:flags.1?int video:flags.3?InputDocument = InputMedia;\n", 3)
	check("boolFalse#bc799737\t= Bool; // note\n", 1)
	check("boolFalse#bc799737 = Bool;\n//"+strings.Repeat("x", 1<<20)+"\nboolTrue#997275b5 = Bool;\n", 2)
}

func TestValidateCancellationAndLayerConsistency(t *testing.T) {
	b := fixtureBundle(100, baseFixtureDecls())
	o := fixtureOptions()
	b.Meta.Layer = 101
	if _, _, err := Validate(context.Background(), b, o); !errors.Is(err, ErrValidate) {
		t.Fatalf("accepted conflicting layer marker: %v", err)
	}
	b.Meta.Layer = 100
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	o.TDLibLayer = func(context.Context) (int, error) { t.Fatal("cancelled work reached callback"); return 0, nil }
	if _, _, err := Validate(ctx, b, o); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled validation: %v", err)
	}
}

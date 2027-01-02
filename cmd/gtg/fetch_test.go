package main

import (
	"bytes"
	"context"
	"fmt"
	"github.com/i-execute/GTG/internal/testschema"
	"github.com/i-execute/GTG/schema"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestFetchPublishesOnlyVerifiedCandidate(t *testing.T) {
	var reject atomic.Bool
	reject.Store(true)
	next := testschema.Next(t, "../../schema")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/api.tl"):
			if reject.Load() {
				fmt.Fprintf(w, "// LAYER %d\ninvalid schema\n", next.Meta.Layer+1)
			} else {
				w.Write(next.API)
			}
		case strings.HasSuffix(r.URL.Path, "/mtproto.tl"):
			w.Write(next.MTProto)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	dir := t.TempDir()
	store, e := schema.NewDesktop(schema.DesktopOptions{Dir: dir, Client: srv.Client(), PrimaryBase: srv.URL, MirrorBase: srv.URL, ResolveCommit: func(context.Context, string) string { return "" }})
	if e != nil {
		t.Fatal(e)
	}
	v := validateOptions(false)
	v.SkipTDLib = true
	if e = runFetchStore(context.Background(), store, dir, v); e == nil {
		t.Fatal("cold invalid schema published")
	}
	for _, p := range []string{"api.tl", "mtproto.tl", "meta.json"} {
		if _, e = os.Stat(filepath.Join(dir, p)); !os.IsNotExist(e) {
			t.Fatalf("invalid cold cache file %s: %v", p, e)
		}
	}
	reject.Store(false)
	if e = runFetchStore(context.Background(), store, dir, v); e != nil {
		t.Fatal(e)
	}
	old, e := store.Load()
	if e != nil {
		t.Fatal(e)
	}
	reject.Store(true)
	if e = runFetchStore(context.Background(), store, dir, v); e == nil {
		t.Fatal("warm invalid schema published")
	}
	current, e := store.Load()
	if e != nil || !bytes.Equal(old.API, current.API) || !old.Meta.FetchedAt.Equal(current.Meta.FetchedAt) {
		t.Fatalf("inactive cache changed: %v", e)
	}
	if e = runUse(dir, "offline"); e != nil {
		t.Fatal(e)
	}
	if e = runVerify(context.Background(), dir, false); e != nil {
		t.Fatal(e)
	}
	if e = runDiff(dir); e != nil {
		t.Fatal(e)
	}
}

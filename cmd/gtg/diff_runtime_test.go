package main

import (
	"context"
	"github.com/i-execute/GTG/schema"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestDiffMatchesWhatOfflineClientRuns(t *testing.T) {
	api, e := os.ReadFile("../../schema/builtin_api.tl")
	if e != nil {
		t.Fatal(e)
	}
	mt, e := os.ReadFile("../../schema/builtin_mtproto.tl")
	if e != nil {
		t.Fatal(e)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api.tl":
			w.Write(api)
		case "/mtproto.tl":
			w.Write(mt)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	dir := t.TempDir()
	s, e := schema.NewDesktop(schema.DesktopOptions{Dir: dir, PrimaryBase: srv.URL, MirrorBase: srv.URL, Client: srv.Client()})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Fetch(context.Background()); e != nil {
		t.Fatal(e)
	}
	srv.Close()
	diff, e := cachedDiff(context.Background(), dir)
	if e != nil {
		t.Fatal(e)
	}
	if len(diff.Added) != 0 || len(diff.Removed) != 0 || len(diff.Changed) != 0 {
		t.Fatal(diff.Summary(), diff.Examples(10))
	}
}

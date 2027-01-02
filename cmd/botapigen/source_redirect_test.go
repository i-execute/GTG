package main

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/i-execute/GTG/internal/botdocs"
)

type docsRedirect func(*http.Request) (*http.Response, error)

func (f docsRedirect) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestGeneratorKeepsPreviousCatalogOnOriginChange(t *testing.T) {
	dir := t.TempDir()
	spec, snapshot := filepath.Join(dir, "spec.json"), filepath.Join(dir, "source.html.gz")
	old := map[string][]byte{}
	for dest, src := range map[string]string{spec: "../../botapi/spec.json", snapshot: "../../botapi/source.html.gz"} {
		b, e := os.ReadFile(src)
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(dest, b, 0600); e != nil {
			t.Fatal(e)
		}
		old[dest] = b
	}
	n := 0
	client := &http.Client{Transport: docsRedirect(func(req *http.Request) (*http.Response, error) {
		n++
		return &http.Response{StatusCode: 302, Header: http.Header{"Location": {"https://example.invalid/docs"}}, Body: http.NoBody, Request: req}, nil
	})}
	err := fetchSpecWithClient(context.Background(), client, spec, snapshot)
	if !errors.Is(err, botdocs.ErrRejected) || n != 1 {
		t.Fatalf("%v; requests=%d", err, n)
	}
	for dest, want := range old {
		got, e := os.ReadFile(dest)
		if e != nil || !bytes.Equal(got, want) {
			t.Fatalf("old publication changed: %s (%v)", dest, e)
		}
	}
}

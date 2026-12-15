package botapi

import (
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/i-execute/GTG/schema"
)

func loadSourcePage(t *testing.T) []byte {
	t.Helper()
	file, err := os.Open("source.html.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	body, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestBotAPIRefreshFromSource(t *testing.T) {
	body := loadSourcePage(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(body)
	}))
	defer server.Close()
	previous := catalogSource
	catalogSource = server.URL
	defer func() { catalogSource = previous }()

	layerBefore := schema.BuiltinLayer()
	digestBefore := schema.BuiltinSHA256()
	if err := RefreshCatalog(context.Background(), server.Client()); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	state := catalog.Load()
	if len(state.types) == 0 || len(state.methods) == 0 {
		t.Fatalf("catalog empty: %d types %d methods", len(state.types), len(state.methods))
	}
	found := false
	for _, method := range state.methods {
		if method.Name == "sendMessage" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("sendMessage missing after refresh")
	}
	if schema.BuiltinLayer() != layerBefore || schema.BuiltinSHA256() != digestBefore {
		t.Fatal("mtproto schema touched by bot api refresh")
	}
	t.Logf("botapi-refresh: %d types %d methods loaded, mtproto schema untouched", len(state.types), len(state.methods))
}

func TestBotAPIRefreshRejectsInvalidSource(t *testing.T) {
	body := loadSourcePage(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(body)
	}))
	defer server.Close()
	previous := catalogSource
	catalogSource = server.URL
	defer func() { catalogSource = previous }()
	if err := RefreshCatalog(context.Background(), server.Client()); err != nil {
		t.Fatal(err)
	}
	before := catalog.Load()
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("<html><body>no tables</body></html>"))
	}))
	defer bad.Close()
	catalogSource = bad.URL
	if err := RefreshCatalog(context.Background(), bad.Client()); err == nil {
		t.Fatal("invalid source accepted")
	}
	after := catalog.Load()
	if after != before {
		t.Fatal("catalog replaced by invalid source")
	}
	empty := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer empty.Close()
	catalogSource = empty.URL
	if err := RefreshCatalog(context.Background(), empty.Client()); err == nil {
		t.Fatal("http error accepted")
	}
	if catalog.Load() != before {
		t.Fatal("catalog replaced by http error")
	}
	t.Logf("botapi-refresh-negative: invalid html and http errors rejected, catalog preserved")
}

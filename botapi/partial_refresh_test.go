package botapi

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/i-execute/GTG/internal/botdocs"
)

func TestRemoteCatalogTruncatedAtValidMethodBoundary(t *testing.T) {
	full := loadSourcePage(t)
	start := bytes.LastIndex(full, []byte(`<h4><a class="anchor" name="getgamehighscores"`))
	if start < 0 {
		t.Fatal("fixture boundary missing")
	}
	cut := full[:start]
	spec, err := botdocs.Parse(cut)
	if err != nil {
		t.Fatalf("fixture must remain a syntactically valid fragment: %v", err)
	}
	for _, m := range spec.Methods {
		if m.Name == "getGameHighScores" {
			t.Fatal("cut did not remove the method")
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(cut) }))
	defer server.Close()
	previousURL, previous := catalogSource, catalog.Load()
	defer func() { catalogSource = previousURL; catalog.Store(previous) }()
	catalogSource = server.URL
	if err := RefreshCatalog(context.Background(), server.Client()); err == nil || catalog.Load() != previous {
		t.Fatalf("truncated HTTP 200 page replaced the active catalog: error=%v", err)
	}
}

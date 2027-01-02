package botapi

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/i-execute/GTG/internal/botdocs"
)

type docsRedirectTransport func(*http.Request) (*http.Response, error)

func (f docsRedirectTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestOriginChangeKeepsActiveCatalog(t *testing.T) {
	old := catalog.Load()
	n := 0
	client := &http.Client{Transport: docsRedirectTransport(func(req *http.Request) (*http.Response, error) {
		n++
		return &http.Response{StatusCode: 302, Header: http.Header{"Location": {"https://example.invalid/docs"}}, Body: http.NoBody, Request: req}, nil
	})}
	err := RefreshCatalog(context.Background(), client)
	if !errors.Is(err, botdocs.ErrRejected) || catalog.Load() != old || n != 1 {
		t.Fatalf("err=%v; old catalog retained=%v, requests=%d", err, catalog.Load() == old, n)
	}
}

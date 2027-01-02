package schema

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestPinnedTDLibDoesNotFollowRedirect(t *testing.T) {
	var requests []string
	tr := schemaTransport(func(r *http.Request) (*http.Response, error) {
		requests = append(requests, r.URL.String())
		h := make(http.Header)
		if len(requests) == 1 {
			h.Set("Location", "https://different.example.invalid/schema")
			return &http.Response{Request: r, StatusCode: 302, Header: h, Body: io.NopCloser(strings.NewReader(""))}, nil
		}
		return nil, fmt.Errorf("unexpected follow")
	})
	s, e := NewTDLib(TDLibOptions{Dir: t.TempDir(), Revision: tdTestCommit, Client: &http.Client{Transport: tr}})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.FetchCandidate(context.Background()); e == nil || len(requests) != 1 {
		t.Fatalf("immutable source followed a redirect %v: %v", requests, e)
	}
}
func TestTDLibRejectsMalformedOrConflictingEmbeddedMarker(t *testing.T) {
	for _, marker := range []string{"// LAYER 42\n// LAYER 34\n", "// LAYER 999999999999999999999\n", "// LAYER -2\n"} {
		s := sourceFixtureStore(t, t.TempDir(), tdTestCommit, 42, 10, "wire")
		client := s.client.Transport
		s.client.Transport = schemaTransport(func(r *http.Request) (*http.Response, error) {
			if strings.HasSuffix(r.URL.Path, "telegram_api.tl") {
				return &http.Response{Request: r, StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(marker + "x#1 = X;"))}, nil
			}
			return client.RoundTrip(r)
		})
		if _, e := s.FetchCandidate(context.Background()); e == nil {
			t.Fatalf("accepted suspicious embedded layer metadata: %q", marker)
		}
	}
}

package botdocs

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestDownloadRedirects(t *testing.T) {
	for _, tt := range []struct {
		name, location string
		allowed        bool
	}{
		{"relative", "/new-docs", true},
		{"canonical port", "https://CORE.telegram.org:443/new-docs", true},
		{"changed origin", "https://example.invalid/new-docs", false},
		{"protocol", "http://core.telegram.org/new-docs", false},
		{"port", "https://core.telegram.org:444/new-docs", false},
		{"userinfo", "https://ignored@core.telegram.org/new-docs", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var calls, approved int
			client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				if calls == 1 {
					return &http.Response{StatusCode: 302, Header: http.Header{"Location": {tt.location}}, Body: http.NoBody, Request: r}, nil
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("page")), Request: r}, nil
			}), CheckRedirect: func(*http.Request, []*http.Request) error { approved++; return nil }}
			body, err := Download(context.Background(), client, SourceURL)
			if tt.allowed {
				if err != nil || string(body) != "page" || calls != 2 || approved != 1 {
					t.Fatalf("allowed: %q, %v, %d, %d", body, err, calls, approved)
				}
			} else if !errors.Is(err, ErrRejected) || calls != 1 || approved != 0 {
				t.Fatalf("denied: %v, calls=%d policy=%d", err, calls, approved)
			}
		})
	}
}

func TestDownloadRespectsClientVetoAndRedirectLimit(t *testing.T) {
	for _, veto := range []bool{false, true} {
		n := 0
		client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			n++
			return &http.Response{StatusCode: 302, Header: http.Header{"Location": {"/again"}}, Body: http.NoBody, Request: r}, nil
		})}
		denied := errors.New("owner policy")
		if veto {
			client.CheckRedirect = func(*http.Request, []*http.Request) error { return denied }
		}
		_, err := Download(context.Background(), client, SourceURL)
		if veto && (!errors.Is(err, denied) || n != 1) || !veto && (!errors.Is(err, ErrRejected) || n != 10) {
			t.Fatalf("veto=%v: %v after %d requests", veto, err, n)
		}
	}
}

func TestSameOrigin(t *testing.T) {
	host, err := url.Parse(SourceURL)
	if err != nil || sameOrigin(nil, host) || sameOrigin(host, nil) {
		t.Fatal("nil origin must be rejected")
	}
}

func TestExplicitSourceKeepsItsOwnRedirectPolicy(t *testing.T) {
	var hops int
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		hops++
		if hops == 1 {
			return &http.Response{StatusCode: 302, Header: http.Header{"Location": {"https://mirror.invalid/page"}}, Body: http.NoBody, Request: r}, nil
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("local")), Request: r}, nil
	})}
	body, err := Download(context.Background(), client, "https://local.invalid/docs")
	if err != nil || string(body) != "local" || hops != 2 {
		t.Fatalf("explicit source: %q, %v, hops=%d", body, err, hops)
	}
}

func TestDownloadUsesTransportCertificateValidation(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "trusted") }))
	defer server.Close()
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: x509.NewCertPool(), MinVersion: tls.VersionTLS12}}}
	defer client.CloseIdleConnections()
	if _, err := Download(context.Background(), client, server.URL); err == nil {
		t.Fatal("untrusted HTTPS server accepted")
	}
	if b, err := Download(context.Background(), server.Client(), server.URL); err != nil || string(b) != "trusted" {
		t.Fatalf("explicitly trusted local CA: %s %v", b, err)
	}
}

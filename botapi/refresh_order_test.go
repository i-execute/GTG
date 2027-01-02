package botapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"
	"testing"
)

type gateReader struct {
	r       *bytes.Reader
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (g *gateReader) Read(p []byte) (int, error) {
	g.once.Do(func() { close(g.entered); <-g.release })
	return g.r.Read(p)
}
func TestCatalogSlowReadersCannotUndoNewerSuccess(t *testing.T) {
	original := catalog.Load()
	defer catalog.Store(original)
	for _, kind := range []string{"json", "http"} {
		t.Run(kind, func(t *testing.T) {
			first, second := savedCatalog(), savedCatalog()
			first.Revision = "earlier"
			second.Revision = "later"
			raw, _ := json.Marshal(first)
			if kind == "http" {
				raw = loadSourcePage(t)
			}
			gate := &gateReader{r: bytes.NewReader(raw), entered: make(chan struct{}), release: make(chan struct{})}
			done := make(chan error, 1)
			go func() {
				if kind == "json" {
					done <- ApplyCatalogJSON(gate)
					return
				}
				fetcher := &http.Client{Transport: albumRoundTrip(func(r *http.Request) (*http.Response, error) {
					return &http.Response{StatusCode: 200, Body: io.NopCloser(gate), Header: make(http.Header), Request: r}, nil
				})}
				done <- RefreshCatalog(context.Background(), fetcher)
			}()
			<-gate.entered
			err := ApplySpec(second)
			close(gate.release)
			older := <-done
			if err != nil || !errors.Is(older, ErrCatalogSuperseded) || CatalogInfo().Revision != "later" {
				t.Fatalf("older read won: first=%v, second=%v, active=%s", older, err, CatalogInfo().Revision)
			}
		})
	}
}
func TestCatalogCancelledAfterBodyReadDoesNotPublish(t *testing.T) {
	original := catalog.Load()
	defer catalog.Store(original)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	raw := loadSourcePage(t)
	fetcher := &http.Client{Transport: albumRoundTrip(func(r *http.Request) (*http.Response, error) {
		cancel()
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(raw)), Header: make(http.Header), Request: r}, nil
	})}
	err := RefreshCatalog(ctx, fetcher)
	if !errors.Is(err, context.Canceled) || catalog.Load() != original {
		t.Fatalf("canceled refresh published: %v", err)
	}
}

func TestCatalogRejectedNewerUpdateDoesNotInvalidateEarlierSuccess(t *testing.T) {
	original := catalog.Load()
	defer catalog.Store(original)
	first := savedCatalog()
	first.Revision = "slow-success"
	b, _ := json.Marshal(first)
	gate := &gateReader{r: bytes.NewReader(b), entered: make(chan struct{}), release: make(chan struct{})}
	done := make(chan error, 1)
	go func() { done <- ApplyCatalogJSON(gate) }()
	<-gate.entered
	bad := ApplySpec(CatalogSpec{})
	close(gate.release)
	if err := <-done; err != nil || bad == nil || CatalogInfo().Revision != "slow-success" {
		t.Fatalf("first=%v bad=%v active=%s", err, bad, CatalogInfo().Revision)
	}
}

package botapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"
)

func TestRemoteOlderDateKeptOutAndExplicitRollbackWorks(t *testing.T) {
	prev := catalog.Load()
	defer catalog.Store(prev)
	source := loadSourcePage(t)
	doc := func(date string) []byte {
		page := bytes.Replace(source, []byte(GeneratedSchemaRevision), []byte(date), 1)
		if bytes.Equal(page, source) {
			t.Fatal("revision fixture unavailable")
		}
		return page
	}
	fetch := func(page []byte) error {
		c := &http.Client{Transport: albumRoundTrip(func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(page)), Header: make(http.Header), Request: r}, nil
		})}
		return RefreshCatalog(context.Background(), c)
	}
	base := savedCatalog()
	base.Revision = "not-a-date"
	if e := ApplySpec(base); e != nil {
		t.Fatal(e)
	}
	latest := doc("July 11, 2025")
	if e := fetch(latest); e != nil {
		t.Fatal(e)
	}
	good := CatalogInfo()
	if good.Revision != "July 11, 2025" {
		t.Fatal(good)
	}
	if e := fetch(doc("June 30, 2025")); !errors.Is(e, ErrCatalogSuperseded) || CatalogInfo() != good {
		t.Fatal(e, CatalogInfo())
	}
	sameDay := bytes.Replace(latest, []byte("</body>"), []byte("<!-- updated same day --></body>"), 1)
	if e := fetch(sameDay); e != nil || CatalogInfo().Digest == good.Digest {
		t.Fatal("same-day edit rejected", e)
	}
	base.Revision = "May 1, 2025"
	if e := ApplySpec(base); e != nil || CatalogInfo().Revision != base.Revision {
		t.Fatal("trusted ApplySpec refused", e)
	}
	base.Revision = "April 1, 2025"
	raw, e := json.Marshal(base)
	if e != nil {
		t.Fatal(e)
	}
	if e := ApplyCatalogJSON(bytes.NewReader(raw)); e != nil || CatalogInfo().Revision != base.Revision {
		t.Fatal("trusted JSON refused", e)
	}
}

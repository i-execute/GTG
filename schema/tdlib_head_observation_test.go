package schema

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestLatestTDLibHeadCacheHitSupersedesEarlierSameLayerCandidate(t *testing.T) {
	ctx, dir := context.Background(), t.TempDir()
	a, b := strings.Repeat("a", 40), strings.Repeat("b", 40)
	first := sourceFixtureStore(t, dir, a, 42, 1, "first")
	if _, e := first.Fetch(ctx); e != nil {
		t.Fatal(e)
	}
	old := sourceFixtureStore(t, dir, b, 42, 10, "old")
	candidate, e := old.FetchCandidate(ctx)
	if e != nil {
		t.Fatal(e)
	}
	head, e := NewTDLib(TDLibOptions{Dir: dir, Client: &http.Client{Transport: schemaTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != DefaultCommitURL {
			return nil, fmt.Errorf("unexpected raw fetch %s", r.URL)
		}
		return &http.Response{Request: r, StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"sha":"` + a + `"}`)), Header: make(http.Header)}, nil
	})}})
	if e != nil {
		t.Fatal(e)
	}
	head.now = func() time.Time { return time.Unix(20, 0) }
	check, e := head.FetchCandidate(ctx)
	if e != nil || check.Meta.FetchedAt.Unix() != 20 {
		t.Fatalf("new HEAD time not carried in candidate: %v %v", check.Meta.FetchedAt, e)
	}
	disk, e := head.Load()
	if e != nil || disk.Meta.FetchedAt.Unix() != 1 {
		t.Fatal("candidate mutated disk")
	}
	if _, e = head.Fetch(ctx); e != nil {
		t.Fatal(e)
	}
	if e = old.restore(ctx, candidate, true, false); !errors.Is(e, ErrStaleCache) {
		t.Fatalf("late stale same-layer publication: %v", e)
	}
	disk, e = head.Load()
	if e != nil || disk.Meta.Commit != a || disk.Meta.FetchedAt.Unix() != 20 {
		t.Fatalf("offline snapshot %s %v %v", disk.Meta.Commit, disk.Meta.FetchedAt, e)
	}
	pin := sourceFixtureStore(t, dir, a, 42, 30, "pinned")
	got, e := pin.Fetch(ctx)
	if e != nil || got.Meta.FetchedAt.Unix() != 20 {
		t.Fatalf("pin incorrectly claimed observation of HEAD %#v %v", got.Meta, e)
	}
}

func TestTDLibDirectFetchDoesNotPublishUnusableWire(t *testing.T) {
	ctx, dir := context.Background(), t.TempDir()
	a, b := strings.Repeat("a", 40), strings.Repeat("b", 40)
	good := sourceFixtureStore(t, dir, a, 42, 10, "good")
	if _, e := good.Fetch(ctx); e != nil {
		t.Fatal(e)
	}
	next := sourceFixtureStore(t, dir, b, 43, 20, "new")
	transport := next.client.Transport
	next.client.Transport = schemaTransport(func(r *http.Request) (*http.Response, error) {
		if strings.HasSuffix(r.URL.Path, "telegram_api.tl") {
			return &http.Response{Request: r, StatusCode: 200, Body: io.NopCloser(strings.NewReader("future#123 unresolved:%MissingTarget = Future;")), Header: make(http.Header)}, nil
		}
		return transport.RoundTrip(r)
	})
	if raw, e := next.FetchCandidate(ctx); e != nil || raw.Meta.Commit != b {
		t.Fatal("candidate must still expose raw input for diagnostics", e)
	}
	if _, e := next.Fetch(ctx); e == nil {
		t.Error("uncompilable TDLib revision became last-good cache")
	}
	disk, e := good.Load()
	if e != nil || disk.Meta.Commit != a {
		t.Fatal("last-good source replaced", disk.Meta.Commit, e)
	}
}

func TestTDLibBlockCommentLayerIgnored(t *testing.T) {
	n, e := layerFromTL([]byte("/*\n// LAYER 7\n*/\n// LAYER 42\n// /* just prose\n"))
	if n != 42 || e != nil {
		t.Fatalf("layer=%d, error=%v", n, e)
	}
}

package schema

import (
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/i-execute/GTG/tl"
)

type observationTarget struct {
	calls   []string
	onFirst func()
}

func (t *observationTarget) SetSchema(s *tl.Schema, layer int) error {
	name := "oldMarker"
	if _, ok := s.Declaration("newMarker"); ok {
		name = "newMarker"
	}
	t.calls = append(t.calls, name)
	if len(t.calls) == 1 && t.onFirst != nil {
		t.onFirst()
	}
	return nil
}

func labelledObservation(t *testing.T, dir, commit string, at int64, name string) *DesktopStore {
	t.Helper()
	s := sourceFixtureStore(t, dir, commit, BuiltinLayer()+1, at, name)
	original := s.client.Transport
	s.client.Transport = schemaTransport(func(r *http.Request) (*http.Response, error) {
		if strings.HasSuffix(r.URL.Path, "/telegram_api.tl") {
			return &http.Response{Request: r, StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(fixtureLine(fixtureDecl{name: name, result: "Marker"}) + "\n"))}, nil
		}
		return original.RoundTrip(r)
	})
	return s
}

func TestLoaderDoesNotKeepSupersededTDLibRevision(t *testing.T) {
	for _, racing := range []bool{false, true} {
		t.Run(fmt.Sprintf("during_publish_%t", racing), func(t *testing.T) {
			dir := t.TempDir()
			a, b := strings.Repeat("a", 40), strings.Repeat("b", 40)
			old := labelledObservation(t, dir, a, 10, "oldMarker")
			newer := labelledObservation(t, dir, b, 20, "newMarker")
			advance := func() {
				if _, err := newer.Fetch(t.Context()); err != nil {
					t.Fatal(err)
				}
			}
			target := &observationTarget{}
			if racing {
				target.onFirst = advance
			} else {
				advance()
			}
			loader, err := NewLoader(LoaderOptions{Store: old, Mode: ModeTrack, Validation: ValidateOptions{MinDeclarations: 1}})
			if err != nil {
				t.Fatal(err)
			}
			got, err := loader.Apply(t.Context(), target)
			if err != nil {
				t.Fatal(err)
			}
			disk, err := newer.Load()
			if err != nil {
				t.Fatal(err)
			}
			want := []string{"newMarker"}
			if racing {
				want = []string{"oldMarker", "newMarker"}
			}
			if got.Meta.Commit != b || loader.Current().Meta.Commit != b || disk.Meta.Commit != b || !slices.Equal(target.calls, want) {
				t.Fatalf("returned=%s loader=%s disk=%s target=%v", got.Meta.Commit, loader.Current().Meta.Commit, disk.Meta.Commit, target.calls)
			}
		})
	}
}

func TestLoaderOfflineRejectsConflictingImmutableRevision(t *testing.T) {
	dir := t.TempDir()
	id := strings.Repeat("a", 40)
	first := labelledObservation(t, dir, id, 10, "oldMarker")
	_, e := first.Fetch(t.Context())
	if e != nil {
		t.Fatal(e)
	}
	target := &observationTarget{}
	loader, e := NewLoader(LoaderOptions{Mode: ModeOffline, Store: first, Validation: ValidateOptions{MinDeclarations: 1}})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = loader.Apply(t.Context(), target); e != nil {
		t.Fatal(e)
	}
	other := labelledObservation(t, t.TempDir(), id, 20, "newMarker")
	bad, e := other.FetchCandidate(t.Context())
	if e != nil {
		t.Fatal(e)
	}
	if e = first.Restore(bad); e != nil {
		t.Fatal(e)
	}
	got, e := loader.Apply(t.Context(), target)
	if e != nil {
		t.Fatal(e)
	}
	if _, ok := got.Schema.Declaration("newMarker"); ok || len(got.Report.Warnings) == 0 || !slices.Equal(target.calls, []string{"oldMarker", "oldMarker"}) {
		t.Fatalf("replaced already accepted immutable revision: %v %v", target.calls, got.Report.Warnings)
	}
}

func TestLoaderOfflineObservationNeverMovesBackwards(t *testing.T) {
	dir := t.TempDir()
	id := strings.Repeat("c", 40)
	existing := labelledObservation(t, dir, id, 30, "oldMarker")
	bundle, e := existing.Fetch(t.Context())
	if e != nil {
		t.Fatal(e)
	}
	loader, e := NewLoader(LoaderOptions{Mode: ModeOffline, Store: existing, Validation: ValidateOptions{MinDeclarations: 1}})
	if e != nil {
		t.Fatal(e)
	}
	target := &observationTarget{}
	latest, e := loader.Apply(t.Context(), target)
	if e != nil {
		t.Fatal(e)
	}
	bundle.Meta.FetchedAt = bundle.Meta.FetchedAt.Add(-10 * time.Second)
	if e = existing.Restore(bundle); e != nil {
		t.Fatal(e)
	}
	got, e := loader.Apply(t.Context(), target)
	if e != nil {
		t.Fatal(e)
	}
	if !got.Meta.FetchedAt.Equal(latest.Meta.FetchedAt) || !loader.Current().Meta.FetchedAt.Equal(latest.Meta.FetchedAt) {
		t.Fatalf("latest=%s reobserved=%s", latest.Meta.FetchedAt, got.Meta.FetchedAt)
	}
}

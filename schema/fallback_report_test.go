package schema

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestBuiltinReportsDescribeActualAvailableSchema(t *testing.T) {
	ctx := context.Background()
	l, e := NewLoader(LoaderOptions{Mode: ModePinned})
	if e != nil {
		t.Fatal(e)
	}
	fromLoader, e := l.Apply(ctx, &loaderTarget{})
	if e != nil {
		t.Fatal(e)
	}
	resolved, e := Resolve(ctx, ResolveOptions{Mode: ModePinned})
	if e != nil {
		t.Fatal(e)
	}
	want := CheckCRC([]byte(builtinAPITL), []byte(builtinMTProtoTL), []byte(builtinWireTL))
	for name, a := range map[string]*Accepted{"current": l.Current(), "applied": fromLoader, "resolved": resolved, "runtime": NewBuiltinRuntime(ModePinned, false).Current()} {
		t.Run(name, func(t *testing.T) {
			r := a.Report
			if r.Layer != a.Layer || r.BuiltinLayer != a.Layer || r.Source != "builtin" || r.Declarations != a.Schema.Len() || r.Methods == 0 || r.Constructors+r.Methods != r.Declarations || r.CRCMatches != want.Matches || r.CRCMismatch != want.Mismatch || r.CRCRatio != want.Ratio() || r.TDLibChecked {
				t.Fatalf("incorrect source report %+v", r)
			}
		})
	}
}

func TestFirstFallbackExplainsBothMissingSources(t *testing.T) {
	ctx := context.Background()
	st, e := NewTDLib(TDLibOptions{Dir: t.TempDir(), Client: &http.Client{Transport: schemaTransport(func(r *http.Request) (*http.Response, error) {
		return nil, fmt.Errorf("upstream is temporarily unavailable")
	})}})
	if e != nil {
		t.Fatal(e)
	}
	l, e := NewLoader(LoaderOptions{Mode: ModeTrack, Store: st})
	if e != nil {
		t.Fatal(e)
	}
	a, e := l.Apply(ctx, &loaderTarget{})
	if e != nil {
		t.Fatal(e)
	}
	r, e := Resolve(ctx, ResolveOptions{Mode: ModeTrack, Store: st, Fallback: true})
	if e != nil {
		t.Fatal(e)
	}
	for _, acc := range []*Accepted{a, r} {
		warnings := strings.Join(acc.Report.Warnings, " ")
		if !strings.Contains(warnings, "upstream is temporarily unavailable") || !strings.Contains(warnings, "cache") || acc.Report.Source != "builtin" {
			t.Fatalf("fallback missing source diagnostics: %q, source=%q", warnings, acc.Report.Source)
		}
	}
	if len(l.Current().Report.Warnings) != 0 {
		t.Fatal("transient failure persisted as data")
	}
	for _, mode := range []Mode{ModeOffline, ModeTrack} {
		a, e := Resolve(ctx, ResolveOptions{Mode: mode, Fallback: true})
		if e != nil || len(a.Report.Warnings) == 0 {
			t.Fatalf("silent fallback on unconfigured %s cache: %v", mode, e)
		}
	}
}

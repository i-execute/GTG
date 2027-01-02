package schema

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestCRCChecksLogicalTLStatements(t *testing.T) {
	s := []byte("boolFalse#bc799737 =\n Bool; boolTrue#997275b5 // inline\n = Bool;")
	r := CheckCRC(s)
	if r.Total != 2 || r.Matches != 2 || r.Mismatch != 0 {
		t.Fatalf("incomplete CRC coverage: %+v", r)
	}
}

func TestCRCIncompleteStatementIsNotAFullMatch(t *testing.T) {
	r := CheckCRC([]byte("boolTrue#997275b5 = Bool;\nincomplete#a fields:int"))
	if r.Total != 2 || r.Matches != 1 || r.Mismatch != 1 {
		t.Fatal(r)
	}
}

func TestTruncatedTDLibUpdateCannotOverwriteLastGoodSchema(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	goodRev, badRev := strings.Repeat("a", 40), strings.Repeat("b", 40)
	install := func(rev, text string, stamp int64) (*Accepted, error) {
		s := sourceFixtureStore(t, dir, rev, 42, stamp, "wire")
		tr := s.client.Transport
		s.client.Transport = schemaTransport(func(r *http.Request) (*http.Response, error) {
			if strings.HasSuffix(r.URL.Path, "telegram_api.tl") {
				return &http.Response{Request: r, StatusCode: 200, Body: io.NopCloser(strings.NewReader(text)), Header: make(http.Header)}, nil
			}
			return tr.RoundTrip(r)
		})
		return TrackAndPersist(ctx, ResolveOptions{Mode: ModeTrack, Store: s, Validate: ValidateOptions{BuiltinLayer: 1, BuiltinDecls: 2, MinDeclarations: 2, MinCRCRatio: .9}})
	}
	source := "boolFalse#bc799737 =\n Bool;\nconfig = Config;\n---functions---\nhelp.getConfig#c4f9186b\n = Config;\n"
	a, e := install(goodRev, source, 10)
	if e != nil {
		t.Fatal(e)
	}
	if p, ok := a.Registry.PlanByName("help.getConfig"); !ok || !p.Function || p.Result != "Config" {
		t.Fatal("split method not present")
	}
	if _, e = install(badRev, source+"incomplete#abc id:long", 20); e == nil {
		t.Fatal("incomplete update accepted")
	}
	s, e := NewTDLib(TDLibOptions{Dir: dir})
	if e != nil {
		t.Fatal(e)
	}
	good, e := s.Load()
	if e != nil || good.Meta.Commit != goodRev {
		t.Fatalf("bad update damaged previous cache: %+v %v", good.Meta, e)
	}
}

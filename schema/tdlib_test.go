package schema

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"reflect"
	"strings"
	"testing"
)

const tdTestCommit = "1234567890123456789012345678901234567890"

var testTDLibRawAPI = strings.Replace(strings.TrimPrefix(testAPITL, "// LAYER 42\n"), "---functions---", "config = Config;\n---functions---", 1)

func TestTDLibSameCommitAcrossFilesAndOfflineSourceLock(t *testing.T) {
	rawAPI := testTDLibRawAPI
	var requests []string
	header := "constexpr int32 MTPROTO_LAYER = 42;\n"
	tr := schemaTransport(func(r *http.Request) (*http.Response, error) {
		loc := r.URL.String()
		requests = append(requests, loc)
		data := ""
		switch loc {
		case DefaultCommitURL:
			data = `{"sha":"` + tdTestCommit + `"}`
		case tdlibURL(tdTestCommit, "Version.h"):
			data = header
		case tdlibURL(tdTestCommit, "telegram_api.tl"):
			data = rawAPI
		case tdlibURL(tdTestCommit, "mtproto_api.tl"):
			data = testMTPROTO
		default:
			return nil, fmt.Errorf("unexpected access: %s", loc)
		}
		return &http.Response{Request: r, StatusCode: 200, Body: io.NopCloser(strings.NewReader(data)), Header: make(http.Header)}, nil
	})
	store, e := NewTDLib(TDLibOptions{Dir: t.TempDir(), Client: &http.Client{Transport: tr}})
	if e != nil {
		t.Fatal(e)
	}
	b, e := store.Fetch(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	if b.Meta.Layer != 42 || b.Meta.Commit != tdTestCommit || string(b.API) != "// LAYER 42\n"+rawAPI || string(b.MTProto) != testMTPROTO {
		t.Fatalf("incorrect source conversion %+v", b.Meta)
	}
	lock, e := b.Meta.TDLibLock()
	if e != nil {
		t.Fatal(e)
	}
	want := []string{DefaultCommitURL, tdlibURL(tdTestCommit, "Version.h"), tdlibURL(tdTestCommit, "telegram_api.tl"), tdlibURL(tdTestCommit, "mtproto_api.tl")}
	if !reflect.DeepEqual(requests, want) {
		t.Fatalf("unexpected requests: %v", requests)
	}
	for n, data := range map[string]string{"Version.h": header, "telegram_api.tl": rawAPI, "mtproto_api.tl": testMTPROTO} {
		if lock.Files[n] != tdlibInfo(tdlibURL(tdTestCommit, n), []byte(data)) {
			t.Errorf("raw source identity wrong: %s", n)
		}
	}
	requests = nil
	cached, e := store.Load()
	if e != nil || len(requests) != 0 {
		t.Fatalf("offline load: %v %v", requests, e)
	}
	b2, e := store.FetchCandidate(context.Background())
	if e != nil || !reflect.DeepEqual(requests, []string{DefaultCommitURL}) {
		t.Fatalf("same-commit refetch: %v %v", requests, e)
	}
	for _, m := range []DesktopMeta{cached.Meta, b2.Meta} {
		l, e := m.TDLibLock()
		if e != nil || !reflect.DeepEqual(l, lock) {
			t.Fatal(l, e)
		}
	}
	bad := cached
	raw := bad.Meta.Files["telegram_api.tl"]
	raw.SHA256 = strings.Repeat("0", 64)
	bad.Meta.Files["telegram_api.tl"] = raw
	if e := store.Restore(bad); e == nil {
		t.Fatal("accepted incorrect upstream digest")
	}
	if _, e := store.Load(); e != nil {
		t.Fatal("cache replaced on validation error", e)
	}
}

func TestTDLibRejectsInvalidOrMixedRevisions(t *testing.T) {
	if _, e := NewTDLib(TDLibOptions{Dir: t.TempDir(), Revision: "bad/sha"}); e == nil {
		t.Fatal("accepted unsafe revision")
	}
	for _, tc := range []struct {
		name, revision, head, header, body string
		status                             int
	}{{"no commit", "latest", `{}`, "", "", 200}, {"no layer", tdTestCommit, "", "unknown layer", "", 200}, {"conflicting explicit API marker", tdTestCommit, "", "#define MTPROTO_LAYER 43", testAPITL, 200}, {"HTTP error", tdTestCommit, "", "#define MTPROTO_LAYER 42", testAPITL, 503}} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			s, e := NewTDLib(TDLibOptions{Dir: dir, Revision: tc.revision, Client: &http.Client{Transport: schemaTransport(func(r *http.Request) (*http.Response, error) {
				data := tc.head
				switch {
				case strings.HasSuffix(r.URL.Path, "Version.h"):
					data = tc.header
				case strings.HasSuffix(r.URL.Path, "telegram_api.tl"):
					data = tc.body
				case strings.HasSuffix(r.URL.Path, "mtproto_api.tl"):
					data = testMTPROTO
				}
				return &http.Response{Request: r, StatusCode: tc.status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(data))}, nil
			})}})
			if e != nil {
				t.Fatal(e)
			}
			if _, e = s.Fetch(context.Background()); e == nil {
				t.Fatal("accepted invalid source")
			}
			if _, e = os.Stat(dir + "/meta.json"); !os.IsNotExist(e) {
				t.Fatal("wrote invalid source")
			}
		})
	}
}

func TestTDLibRejectsPartialManifest(t *testing.T) {
	m := DesktopMeta{Layer: 1, Source: tdlibSource, Commit: tdTestCommit}
	if _, e := m.TDLibLock(); e == nil {
		t.Fatal("accepted partial provenance")
	}
}

func TestTrackedTDLibRejectsSilentlyDroppedConstructor(t *testing.T) {
	s, e := BuildSchema([]byte("good#1 value:int = Good;\nfuture#2 missing:%Unavailable = Future;"))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = compileTrackedSchema(s, tdlibSource); e == nil {
		t.Fatal("unusable constructor was silently discarded")
	}
}

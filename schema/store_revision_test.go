package schema

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
)

type revisionProbe func(*http.Request) (*http.Response, error)

func (f revisionProbe) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestTDLibRevisionClonePreservesPolicyNotDesktopOrigin(t *testing.T) {
	var request string
	stop := errors.New("stop at local transport")
	client := &http.Client{Transport: revisionProbe(func(r *http.Request) (*http.Response, error) { request = r.URL.String(); return nil, stop })}
	source, err := NewDesktop(DesktopOptions{Dir: t.TempDir(), Client: client, MaxBytes: 5202, PrimaryBase: "https://desktop.example.invalid", MirrorBase: "https://mirror.example.invalid", ResolveCommit: func(context.Context, string) string { t.Fatal("desktop-only hook used for TDLib"); return "" }})
	if err != nil {
		t.Fatal(err)
	}
	rev := strings.Repeat("a", 40)
	clone, err := source.WithTDLibRevision(rev)
	if err != nil || clone == source || clone.dir != source.dir || clone.client != client || clone.maxBytes != 5202 || clone.tdlibRevision != rev || source.tdlibRevision != "" {
		t.Fatalf("invalid clone: %v", err)
	}
	if _, err = clone.FetchCandidate(context.Background()); err == nil || request != "https://raw.githubusercontent.com/tdlib/td/"+rev+"/td/telegram/Version.h" {
		t.Fatalf("wrong first upstream request: %s (%v)", request, err)
	}
	if _, err = source.WithTDLibRevision("../other"); !errors.Is(err, ErrDesktop) {
		t.Fatal(err)
	}
	var empty *DesktopStore
	if _, err = empty.WithTDLibRevision("latest"); !errors.Is(err, ErrDesktop) {
		t.Fatal(err)
	}
}

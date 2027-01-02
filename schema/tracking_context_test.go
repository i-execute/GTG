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

	"github.com/i-execute/GTG/tl"
)

type schemaGateTarget func(*tl.Schema, int) error

func (f schemaGateTarget) SetSchema(s *tl.Schema, n int) error { return f(s, n) }

type schemaTransport func(*http.Request) (*http.Response, error)

func (f schemaTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestQueuedLoaderApplyHonorsCancellation(t *testing.T) {
	l, err := NewLoader(LoaderOptions{Mode: ModePinned})
	if err != nil {
		t.Fatal(err)
	}
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		_, _ = l.Apply(context.Background(), schemaGateTarget(func(*tl.Schema, int) error { close(entered); <-release; return nil }))
	}()
	<-entered
	defer func() { close(release); <-done }()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()
	second := make(chan error, 1)
	go func() {
		_, e := l.Apply(ctx, schemaGateTarget(func(*tl.Schema, int) error { return errors.New("unexpected publication") }))
		second <- e
	}()
	select {
	case e := <-second:
		if !errors.Is(e, context.DeadlineExceeded) {
			t.Fatal(e)
		}
	case <-time.After(400 * time.Millisecond):
		t.Fatal("blocked behind unrelated target after deadline")
	}
}

func TestStoreStopsBeforeCancelledWork(t *testing.T) {
	s, err := New(Options{LockPath: t.TempDir() + "/missing", CacheDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = s.Load(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled Load read lock: %v", err)
	}
	if _, err = s.Refresh(ctx, "latest"); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled Refresh read lock: %v", err)
	}
	called := false
	err = s.Watch(ctx, time.Millisecond, func(Snapshot, error) { called = true })
	if called || !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled watcher notified=%v err=%v", called, err)
	}
}

func TestDesktopPinsBothFilesIncludingMirror(t *testing.T) {
	const revision = "0123456789abcdef0123456789abcdef01234567"
	for _, tc := range []struct{ name, sha string }{{"valid", revision}, {"unavailable", ""}, {"bad", "../../bad"}} {
		t.Run(tc.name, func(t *testing.T) {
			var requests []string
			tr := schemaTransport(func(r *http.Request) (*http.Response, error) {
				u := r.URL.String()
				requests = append(requests, u)
				code := 200
				body := ""
				switch {
				case u == DesktopCommitURL:
					body = fmt.Sprintf(`[{"sha":"%s"}]`, tc.sha)
				case strings.HasSuffix(u, "/api.tl"):
					body = testAPITL
				case strings.HasSuffix(u, "/mtproto.tl") && r.URL.Host == "raw.githubusercontent.com":
					code = 503
				case strings.HasSuffix(u, "/mtproto.tl"):
					body = testMTPROTO
				default:
					t.Errorf("unexpected URL: %s", u)
				}
				return &http.Response{StatusCode: code, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
			})
			s, err := NewDesktop(DesktopOptions{Dir: t.TempDir(), Client: &http.Client{Transport: tr}})
			if err != nil {
				t.Fatal(err)
			}
			b, err := s.FetchCandidate(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if len(requests) != 4 || requests[0] != DesktopCommitURL {
				t.Errorf("revision not selected before files: %v", requests)
			}
			if tc.name == "valid" {
				if b.Meta.Commit != revision {
					t.Error(b.Meta.Commit)
				}
				for _, u := range requests[1:] {
					if !strings.Contains(u, revision) {
						t.Errorf("mutable URL %s", u)
					}
				}
			} else if b.Meta.Commit != "" {
				t.Errorf("false revision: %s", b.Meta.Commit)
			}
		})
	}
}

func TestCustomDesktopDoesNotContactUnrelatedHost(t *testing.T) {
	unexpected := 0
	tr := schemaTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "schema.invalid" {
			unexpected++
			return nil, errors.New("unrelated request")
		}
		body := testMTPROTO
		if strings.HasSuffix(r.URL.Path, "/api.tl") {
			body = testAPITL
		}
		return &http.Response{Request: r, StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	s, err := NewDesktop(DesktopOptions{Dir: t.TempDir(), PrimaryBase: "https://schema.invalid", MirrorBase: "https://schema.invalid", Client: &http.Client{Transport: tr}})
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.FetchCandidate(context.Background())
	if err != nil || b.Meta.Commit != "" || unexpected != 0 {
		t.Fatalf("err=%v commit=%q unrelated=%d", err, b.Meta.Commit, unexpected)
	}
}

package schema

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

func TestLockStoreOverlappingRefreshKeepsPublishedRevision(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	lockPath := filepath.Join(root, "telegram.lock.json")
	initial := revision('a')
	old, latest := revision('b'), revision('c')
	writeLock(t, lockPath, Lock{SchemaRevision: initial, Layer: 1, Schemas: []Source{{Name: "api", Source: "https://test.invalid/original", SHA256: digest([]byte("original"))}}})
	started, resume := make(chan struct{}), make(chan struct{})
	defer func() {
		select {
		case <-resume:
		default:
			close(resume)
		}
	}()
	store := func(rev string, layer int, wait bool) *Store {
		t.Helper()
		s, e := New(Options{LockPath: lockPath, CacheDir: filepath.Join(root, "cache-"+rev), CommitURL: "https://test.invalid/head", SourceBase: "https://test.invalid/raw", Client: &http.Client{Transport: schemaTransport(func(r *http.Request) (*http.Response, error) {
			var body string
			switch r.URL.Path {
			case "/head":
				body = fmt.Sprintf(`{"sha":"%s"}`, rev)
			case "/raw/" + rev + "/td/telegram/Version.h":
				body = fmt.Sprintf("constexpr int32 MTPROTO_LAYER = %d;", layer)
			case "/raw/" + rev + "/td/generate/scheme/api.tl":
				if wait {
					close(started)
					<-resume
				}
				body = "item#11223344 v:int = Item;"
			default:
				return nil, fmt.Errorf("unexpected path %s", r.URL.Path)
			}
			return &http.Response{Request: r, Header: make(http.Header), StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}})
		if e != nil {
			t.Fatal(e)
		}
		return s
	}
	oldStore, newStore := store(old, 2, true), store(latest, 2, false)
	finish := make(chan error, 1)
	go func() { _, e := oldStore.Refresh(ctx, "latest"); finish <- e }()
	<-started
	got, e := newStore.Refresh(ctx, "latest")
	if e != nil || got.Lock.SchemaRevision != latest {
		t.Fatalf("new refresh: %s %v", got.Lock.SchemaRevision, e)
	}
	close(resume)
	if e = <-finish; !errors.Is(e, ErrStaleCache) {
		t.Errorf("stale writer reported %v", e)
	}
	disk, e := ReadLock(lockPath)
	if e != nil || disk.SchemaRevision != latest {
		t.Errorf("published revision became %s: %v", disk.SchemaRevision, e)
	}
}

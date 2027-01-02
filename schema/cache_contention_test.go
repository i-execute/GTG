package schema

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestOfflineResolveCacheLockHonorsContext(t *testing.T) {
	f := newDesktopFixture(t, testAPITL, testMTPROTO, serveSchema(testAPITL, testMTPROTO, false), nil)
	if _, e := f.store.Fetch(context.Background()); e != nil {
		t.Fatal(e)
	}
	fhandle, e := lockCacheContext(context.Background(), f.dir, true)
	if e != nil {
		t.Fatal(e)
	}
	done := false
	defer func() {
		if !done {
			fhandle.Close()
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	returned := make(chan error, 1)
	go func() {
		_, e := Resolve(ctx, ResolveOptions{Mode: ModeOffline, Store: f.store, Fallback: true})
		returned <- e
	}()
	select {
	case e := <-returned:
		if !errors.Is(e, context.DeadlineExceeded) {
			t.Fatalf("expected deadline, got %v", e)
		}
	case <-time.After(300 * time.Millisecond):
		fhandle.Close()
		done = true
		<-returned
		t.Fatal("canceled offline resolve still waited on the filesystem lock")
	}
}

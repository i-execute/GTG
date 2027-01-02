package schema

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestDesktopLateWriteFailurePreservesActiveRevision(t *testing.T) {
	const id = "GTG_TEST_SCHEMA_CAPPED_CHILD"
	if dir := os.Getenv(id); dir != "" {
		store, e := NewDesktop(DesktopOptions{Dir: dir})
		if e != nil {
			t.Fatal(e)
		}
		b, e := store.Load()
		if e != nil {
			t.Fatal(e)
		}
		b.API = []byte(strings.ReplaceAll(string(b.API), "42", "43"))
		b.Meta.Layer = 43
		b.MTProto = append(b.MTProto, '\n')
		for _, n := range []string{"api.tl", "mtproto.tl"} {
			m := b.Meta.Files[n]
			digest := sha256.Sum256(b.File(n))
			m.SHA256 = hex.EncodeToString(digest[:])
			m.Size = int64(len(b.File(n)))
			b.Meta.Files[n] = m
		}
		b.Meta.Source = strings.Repeat("z", 16<<10)
		signal.Ignore(syscall.SIGXFSZ)
		if e = syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: 8192, Max: 8192}); e != nil {
			t.Fatal(e)
		}
		if e = store.Restore(b); e == nil {
			t.Fatal("metadata write should fail after both payloads")
		}
		return
	}
	f := newDesktopFixture(t, testAPITL, testMTPROTO, serveSchema(testAPITL, testMTPROTO, false), nil)
	if _, e := f.store.Fetch(context.Background()); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 2; i++ {
		p := exec.Command(os.Args[0], "-test.run=^TestDesktopLateWriteFailurePreservesActiveRevision$", "-test.count=1")
		p.Env = append(os.Environ(), id+"="+f.dir)
		if out, e := p.CombinedOutput(); e != nil {
			t.Fatalf("writer: %v: %s", e, out)
		}
		got, e := f.store.Load()
		if e != nil || got.Meta.Layer != 42 || string(got.API) != testAPITL || string(got.MTProto) != testMTPROTO {
			t.Fatalf("lost last complete on-disk revision: %v layer=%d", e, got.Meta.Layer)
		}
	}
	committed, e := f.store.Fetch(context.Background())
	if e != nil || string(committed.API) != testAPITL {
		t.Fatalf("retry failed: %v", e)
	}
	for _, n := range []string{"api.tl", "mtproto.tl"} {
		if _, e := os.Lstat(filepath.Join(f.dir, previousPayload(n))); !os.IsNotExist(e) {
			t.Fatalf("left recovery slot for %s after successful retry: %v", n, e)
		}
	}
}

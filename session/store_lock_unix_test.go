//go:build linux || darwin || freebsd || netbsd || openbsd || dragonfly

package session

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSessionLegacyWriterAndUnknownMarkerAreNeverRemoved(t *testing.T) {
	p := filepath.Join(t.TempDir(), "one")
	marker := p + ".lock"
	if err := os.WriteFile(marker, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	before, err := os.Lstat(marker)
	if err != nil {
		t.Fatal(err)
	}
	if err = withUnixStoreLock(p, time.Now().Add(20*time.Millisecond), func() error { t.Fatal("entered with legacy marker held"); return nil }); !errors.Is(err, ErrStore) {
		t.Fatal(err)
	}
	after, err := os.Lstat(marker)
	if err != nil || !os.SameFile(before, after) {
		t.Fatal("marker not retained", err)
	}
	raw, err := os.ReadFile(marker)
	if err != nil || string(raw) != "existing" {
		t.Fatal("marker modified", err)
	}
	if err = os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	if err = withStoreDiskLock(p, func() error {
		f, e := os.OpenFile(marker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e == nil {
			f.Close()
			t.Fatal("legacy writer entered active upgraded transaction")
		}
		if !errors.Is(e, os.ErrExist) {
			return e
		}
		if e = withUnixStoreLock(p, time.Now().Add(20*time.Millisecond), func() error { t.Fatal("two upgraded writers entered"); return nil }); !errors.Is(e, ErrStore) {
			t.Fatal(e)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Lstat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("transient marker retained", err)
	}
	st, err := os.Lstat(marker + ".guard")
	if err != nil || !st.Mode().IsRegular() || st.Mode().Perm() != 0600 || st.Size() != 0 {
		t.Fatal("unexpected persistent guard", err)
	}
}

func TestSessionUnknownGuardAndAmbiguousFilesAreNotReclaimed(t *testing.T) {
	for _, name := range []string{"nonempty", "public", "directory", "symlink", "alias-other-store"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			p := filepath.Join(dir, "one")
			g := p + ".lock.guard"
			m := p + ".lock"
			var e error
			switch name {
			case "nonempty":
				e = os.WriteFile(g, []byte("existing"), 0600)
			case "public":
				e = os.WriteFile(g, nil, 0600)
				if e == nil {
					e = os.Chmod(g, 0644)
				}
			case "directory":
				e = os.Mkdir(g, 0700)
			case "symlink":
				target := filepath.Join(dir, "other")
				e = os.WriteFile(target, nil, 0600)
				if e == nil {
					e = os.Symlink(target, g)
				}
			case "alias-other-store":
				q := filepath.Join(dir, "two")
				e = withStoreDiskLock(q, func() error { return nil })
				if e == nil {
					e = os.Link(q+".lock.guard", m)
				}
			}
			if e != nil {
				t.Fatal(e)
			}
			if e = withUnixStoreLock(p, time.Now().Add(20*time.Millisecond), func() error { t.Fatal("entered unknown lock"); return nil }); !errors.Is(e, ErrStore) {
				t.Fatal(e)
			}
			if name == "alias-other-store" {
				if _, e = os.Lstat(m); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
}

func TestSessionPanicReleasesRecoverableLock(t *testing.T) {
	p := filepath.Join(t.TempDir(), "one")
	func() {
		defer func() {
			if recover() != "fixture" {
				t.Fatal("callback panic not preserved")
			}
		}()
		_ = withStoreDiskLock(p, func() error { panic("fixture") })
	}()
	if err := withStoreDiskLock(p, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
}

func TestSessionReadMissingPathDoesNotCreateGuard(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "missing")
	c, err := NewRawCredential(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Destroy()
	if _, err = LoadFile(p, c); !errors.Is(err, ErrStoreAuthentication) {
		t.Fatal(err)
	}
	if err = RotateFile(p, c, c); !errors.Is(err, ErrStoreAuthentication) {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatal("read-only probe created state", err, entries)
	}
}

func TestSessionReclaimsOnlyItsOwnAbandonedMarker(t *testing.T) {
	p := filepath.Join(t.TempDir(), "one")
	old := p + ".lock"
	if err := withStoreDiskLock(p, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	guard := old + ".guard"
	if err := os.Link(guard, old); err != nil {
		t.Fatal(err)
	}
	before, err := os.Lstat(old)
	if err != nil {
		t.Fatal(err)
	}
	if err = withStoreDiskLock(p, func() error {
		now, e := os.Lstat(old)
		if e != nil {
			return e
		}
		if !os.SameFile(now, before) {
			t.Fatal("left a gap for legacy writer while recovering")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Lstat(old); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("orphaned marker", err)
	}
}

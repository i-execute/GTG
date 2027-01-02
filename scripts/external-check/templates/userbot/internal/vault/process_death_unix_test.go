//go:build linux || darwin || freebsd || netbsd || openbsd || dragonfly

package vault

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestUpgradeProcessLockReopensAfterAbruptExit(t *testing.T) {
	args := os.Args
	if n := len(args); n >= 3 && args[n-3] == "--" && args[n-2] == "local-vault-lock" {
		if _, err := Acquire(args[n-1]); err != nil {
			t.Fatal(err)
		}
		os.Exit(72)
	}
	path := filepath.Join(t.TempDir(), "synthetic")
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestUpgradeProcessLockReopensAfterAbruptExit$", "--", "local-vault-lock", path)
	cmd.Env = []string{}
	var exit *exec.ExitError
	if err = cmd.Run(); !errors.As(err, &exit) || exit.ExitCode() != 72 {
		t.Fatal("child did not acquire its synthetic lock", err)
	}
	lock, err := Acquire(path)
	if err != nil {
		t.Fatal("updated instance blocked by dead prior instance", err)
	}
	defer lock.Release()
	if extra, e := Acquire(path); !errors.Is(e, ErrVaultLocked) {
		if extra != nil {
			extra.Release()
		}
		t.Fatal("double start not refused", e)
	}
}

func TestProcessLockKeepsLegacyPIDMarker(t *testing.T) {
	path := filepath.Join(t.TempDir(), "synthetic")
	marker := path + ".proc.lock"
	if err := os.WriteFile(marker, []byte("pid=999999\n"), 0600); err != nil {
		t.Fatal(err)
	}
	st, err := os.Lstat(marker)
	if err != nil {
		t.Fatal(err)
	}
	if l, e := Acquire(path); !errors.Is(e, ErrVaultLocked) {
		if l != nil {
			l.Release()
		}
		t.Fatal("unknown marker not retained", e)
	}
	after, err := os.Lstat(marker)
	if err != nil || !os.SameFile(st, after) {
		t.Fatal("unknown marker replaced", err)
	}
}

func TestProcessLockBlocksLegacyAndForeignGuard(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "one")
	second := filepath.Join(dir, "two")
	lock, err := Acquire(path)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Release()
	other, err := Acquire(second)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Release()
	if l, e := acquireLegacyProcessLock(path + ".proc.lock"); !errors.Is(e, ErrVaultLocked) {
		if l != nil {
			l.Release()
		}
		t.Fatal("old client entered while updated client held lock", e)
	}
	if err = other.Release(); err != nil {
		t.Fatal(err)
	}
	marker := second + ".proc.lock"
	if err = os.Link(path+".proc.lock.guard", marker); err != nil {
		t.Fatal(err)
	}
	st, err := os.Lstat(marker)
	if err != nil {
		t.Fatal(err)
	}
	if l, e := Acquire(second); !errors.Is(e, ErrVaultLocked) {
		if l != nil {
			l.Release()
		}
		t.Fatal("unrelated guard treated as own", e)
	}
	now, e := os.Lstat(marker)
	if e != nil || !os.SameFile(st, now) {
		t.Fatal("unrelated marker changed", e)
	}
}

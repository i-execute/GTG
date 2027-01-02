package session_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/i-execute/GTG/session"
)

func TestAbruptProcessExitLeavesCommittedStoreReadable(t *testing.T) {
	c := testRaw(t, 0x33)
	defer c.Destroy()
	args := os.Args
	if n := len(args); n >= 3 && args[n-3] == "--" && args[n-2] == "gtg-test-abort-before-commit" {
		e := session.UpdateFile(args[n-1], c, func(s *session.Store) error {
			a, e := s.Get("value")
			if e != nil {
				return e
			}
			defer a.Destroy()
			a.UserID = 444
			if e = s.Put("value", a); e != nil {
				return e
			}
			os.Exit(71)
			return nil
		})
		t.Fatal("subprocess did not reach controlled exit", e)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "fixture.gts")
	a := session.Account{Kind: session.UserAccount, DCID: 2, AuthKey: make([]byte, 256), UserID: 333}
	defer a.Destroy()
	if err := session.UpdateFile(path, c, func(s *session.Store) error { return s.Put("value", a) }); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestAbruptProcessExitLeavesCommittedStoreReadable$", "--", "gtg-test-abort-before-commit", path)
	cmd.Env = []string{}
	if s := os.Getenv("SystemRoot"); s != "" {
		cmd.Env = append(cmd.Env, "SystemRoot="+s)
	}
	var exit *exec.ExitError
	if err := cmd.Run(); !errors.As(err, &exit) || exit.ExitCode() != 71 {
		t.Fatalf("expected synthetic writer exit 71, got %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(raw)
	original, err := session.OpenStore(raw, c)
	if err != nil {
		t.Fatal(err)
	}
	defer original.Destroy()
	v, err := original.Get("value")
	if err != nil || v.UserID != 333 {
		t.Fatal("uncommitted value replaced original", err)
	}
	v.Destroy()
	marker, markerErr := os.Lstat(path + ".lock")
	guard, guardErr := os.Lstat(path + ".lock.guard")
	if markerErr != nil {
		t.Fatal(markerErr)
	}
	if guardErr != nil || !os.SameFile(marker, guard) {
		if err = os.Remove(path + ".lock"); err != nil {
			t.Fatal(err)
		}
	}
	reopened, err := session.LoadFile(path, c)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Destroy()
	if _, err := reopened.Names(); err != nil {
		t.Fatal(err)
	}
}

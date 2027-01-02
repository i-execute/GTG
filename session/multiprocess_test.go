package session_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/i-execute/GTG/session"
)

func testRaw(t *testing.T, b byte) session.Credential {
	t.Helper()
	c, err := session.NewRawCredential(bytes.Repeat([]byte{b}, 32))
	if err != nil {
		t.Fatal(err)
	}
	return c
}
func bump(path string, c session.Credential) error {
	return session.UpdateFile(path, c, func(s *session.Store) error {
		a, err := s.Get("counter")
		if err != nil {
			return err
		}
		defer a.Destroy()
		a.UserID++
		return s.Put("counter", a)
	})
}
func marker(t *testing.T, root, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), nil, 0600); err != nil {
		t.Fatal(err)
	}
}
func awaitMarker(t *testing.T, ctx context.Context, root, name string) {
	t.Helper()
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for {
		_, err := os.Stat(filepath.Join(root, name))
		if err == nil {
			return
		}
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		select {
		case <-ctx.Done():
			t.Fatalf("timeout waiting for %s", name)
		case <-tick.C:
		}
	}
}

func TestSessionCrossProcessTransactions(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	var dir, role string
	args := os.Args
	if n := len(args); n >= 4 && args[n-4] == "--" && args[n-3] == "gtg-session-fixture-worker" {
		dir, role = args[n-2], args[n-1]
	}
	old, next := testRaw(t, 0x24), testRaw(t, 0x67)
	defer old.Destroy()
	defer next.Destroy()
	if role != "" && dir != "" {
		path := filepath.Join(dir, "fixture.gts")
		if role != "rotate" {
			if err := bump(path, old); err != nil {
				t.Fatal("pre-rotation increment", err)
			}
		}
		marker(t, dir, "ready-"+role)
		awaitMarker(t, ctx, dir, "start")
		if role == "rotate" {
			if err := session.RotateFile(path, old, next); err != nil {
				t.Fatal(err)
			}
			marker(t, dir, "rotated")
			return
		}
		for range 4 {
			err := bump(path, old)
			if errors.Is(err, session.ErrStoreAuthentication) {
				err = bump(path, next)
			}
			if err != nil {
				t.Fatal("transaction", err)
			}
		}
		awaitMarker(t, ctx, dir, "rotated")
		if err := bump(path, next); err != nil {
			t.Fatal("post-rotation increment", err)
		}
		return
	}
	dir = t.TempDir()
	path := filepath.Join(dir, "fixture.gts")
	a := session.Account{Kind: session.UserAccount, DCID: 1, AuthKey: bytes.Repeat([]byte{0x78}, 256)}
	defer a.Destroy()
	if err := session.UpdateFile(path, old, func(s *session.Store) error { return s.Put("counter", a) }); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	roles := []string{"one", "two", "three", "rotate"}
	type child struct {
		cmd *exec.Cmd
		out bytes.Buffer
	}
	children := make([]child, len(roles))
	joined := false
	defer func() {
		if !joined {
			cancel()
			for i := range children {
				if c := children[i].cmd; c != nil && c.Process != nil {
					_ = c.Wait()
				}
			}
		}
	}()
	for i, job := range roles {
		c := &children[i]
		c.cmd = exec.CommandContext(ctx, exe, "-test.run=^TestSessionCrossProcessTransactions$", "--", "gtg-session-fixture-worker", dir, job)
		c.cmd.Env = []string{}
		if root := os.Getenv("SystemRoot"); root != "" {
			c.cmd.Env = append(c.cmd.Env, "SystemRoot="+root)
		}
		c.cmd.Stdout = &c.out
		c.cmd.Stderr = &c.out
		if err := c.cmd.Start(); err != nil {
			t.Fatal(err)
		}
	}
	for _, job := range roles {
		awaitMarker(t, ctx, dir, "ready-"+job)
	}
	marker(t, dir, "start")
	for i := range children {
		c := &children[i]
		if err := c.cmd.Wait(); err != nil {
			t.Errorf("%s: %v: %s", roles[i], err, c.out.String())
		}
	}
	joined = true
	if t.Failed() {
		return
	}
	last, err := session.LoadFile(path, next)
	if err != nil {
		t.Fatal(err)
	}
	defer last.Destroy()
	count, err := last.Get("counter")
	if err != nil {
		t.Fatal(err)
	}
	defer count.Destroy()
	const want = 3 * (1 + 4 + 1)
	if count.UserID != want {
		t.Fatalf("lost successful transactions: read %d, want %d", count.UserID, want)
	}
	if _, err := session.LoadFile(path, old); !errors.Is(err, session.ErrStoreAuthentication) {
		t.Fatal("old credential accepted", err)
	}
	if tmp, _ := filepath.Glob(filepath.Join(dir, ".gtg-session-*")); len(tmp) != 0 {
		t.Fatal("transaction scratch files remain")
	}
	if _, err := os.Stat(path + ".lock"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("lock not released: %v", err)
	}
}

package durablefile

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPublishCommunicatesPostRenameFailure(t *testing.T) {
	dir := t.TempDir()
	tmp := filepath.Join(dir, "tmp")
	dst := filepath.Join(dir, "state")
	if err := os.WriteFile(tmp, []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	sentinel := errors.New("filesystem I/O error")
	called := 0
	err := publish(tmp, dst, func(parent string) error {
		called++
		if parent != dir {
			t.Fatal("wrong parent", parent)
		}
		got, e := os.ReadFile(dst)
		if e != nil || string(got) != "new" {
			t.Fatal("directory sync preceded rename", e)
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) || !strings.Contains(err.Error(), "renamed") || called != 1 {
		t.Fatal(err, called)
	}
	if _, e := os.Lstat(tmp); !errors.Is(e, os.ErrNotExist) {
		t.Fatal(e)
	}
}
func TestPublishDoesNotSyncAfterFailedRename(t *testing.T) {
	dir := t.TempDir()
	dst := filepath.Join(dir, "state")
	if err := os.WriteFile(dst, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := publish(filepath.Join(dir, "absent"), dst, func(string) error { t.Fatal("directory sync called after failed rename"); return nil }); err == nil {
		t.Fatal("missing temporary file accepted")
	}
	b, e := os.ReadFile(dst)
	if e != nil || string(b) != "old" {
		t.Fatal(e)
	}
}

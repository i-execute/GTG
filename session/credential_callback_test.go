package session

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestNewFileRejectsInvalidCredentialBeforeCallback(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "not-created")
	path := filepath.Join(dir, "store")
	invalid := Credential{}
	called := false
	err := UpdateFile(path, invalid, func(*Store) error { called = true; return errors.New("side effect already started") })
	if err == nil || called {
		t.Fatalf("invalid credential reached mutation callback: called=%v, err=%v", called, err)
	}
	if _, err = os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("created filesystem state on invalid input: %v", err)
	}
}

package session

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestDeletingActiveAccountSelectsStableSuccessor(t *testing.T) {
	for i := range 16 {
		s := NewStore()
		for j, name := range []string{"initial", "zulu", "atlas", "beta"} {
			a := testAccount(int64(i*4 + j))
			if err := s.Put(name, a); err != nil {
				t.Fatal(err)
			}
			a.Destroy()
		}
		if err := s.Delete("initial"); err != nil {
			t.Fatal(err)
		}
		name, a, err := s.Active()
		if err != nil || name != "atlas" || a.UserID != int64(i*4+2) {
			t.Fatalf("unexpected successor %q, err=%v", name, err)
		}
		a.Destroy()
		s.Destroy()
	}
}

func TestDeletingLastFileCellMakesNoImplicitFilesystemDeletion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session")
	c := loginTestCredential(t)
	defer c.Destroy()
	a := testAccount(7)
	defer a.Destroy()
	if err := UpdateFile(path, c, func(s *Store) error { return s.Put("last", a) }); err != nil {
		t.Fatal(err)
	}
	if err := UpdateFile(path, c, func(s *Store) error { return s.Delete("last") }); !errors.Is(err, ErrStore) {
		t.Fatal("empty GTS2 must return ErrStore", err)
	}
	s, err := LoadFile(path, c)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Destroy()
	n, last, err := s.Active()
	if err != nil || n != "last" || last.UserID != 7 {
		t.Fatal("failed transaction did not preserve original store", err)
	}
	last.Destroy()
}

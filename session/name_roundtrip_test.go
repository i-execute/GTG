package session

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestInvalidNameCannotCommitUnreadableStore(t *testing.T) {
	p := filepath.Join(t.TempDir(), "state")
	c := loginTestCredential(t)
	defer c.Destroy()
	a := testAccount(25)
	defer a.Destroy()
	const name = "учебный-\uFFFD"
	if e := UpdateFile(p, c, func(s *Store) error { return s.Put(name, a) }); e != nil {
		t.Fatal(e)
	}
	previous, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	defer clear(previous)
	invalid := string([]byte{'f', 0xff})
	if e = UpdateFile(p, c, func(s *Store) error { return s.Put(invalid, a) }); !errors.Is(e, ErrStore) {
		t.Fatal("unrepresentable name accepted", e)
	}
	next, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	defer clear(next)
	if !bytes.Equal(previous, next) {
		t.Fatal("rejected update replaced previous state")
	}
	s, e := LoadFile(p, c)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Destroy()
	n, restored, e := s.Active()
	defer restored.Destroy()
	if e != nil || n != name || restored.UserID != 25 {
		t.Fatal("previous active name lost")
	}
}

func TestLegacyInactiveNonUTF8NameCanBeRecovered(t *testing.T) {
	s := NewStore()
	defer s.Destroy()
	c := loginTestCredential(t)
	defer c.Destroy()
	value := testAccount(26)
	defer value.Destroy()
	if e := s.Put("active", value); e != nil {
		t.Fatal(e)
	}
	bad := string([]byte{0xff})
	s.accounts[bad] = cloneAccount(value)
	wire, e := s.Marshal(c)
	if e != nil {
		t.Fatal(e)
	}
	defer clear(wire)
	restored, e := OpenStore(wire, c)
	if e != nil {
		t.Fatal("legacy store must remain readable", e)
	}
	defer restored.Destroy()
	if e = restored.Activate(bad); !errors.Is(e, ErrStore) {
		t.Fatal("must not activate unreadable JSON name", e)
	}
	if e = restored.Delete("active"); !errors.Is(e, ErrStore) {
		t.Fatal("must keep last representable account", e)
	}
	n, active, e := restored.Active()
	defer active.Destroy()
	if e != nil || n != "active" {
		t.Fatal("failed delete changed active record")
	}
	saved, e := restored.Get(bad)
	if e != nil {
		t.Fatal(e)
	}
	defer saved.Destroy()
	if e = restored.Put("recovered", saved); e != nil {
		t.Fatal(e)
	}
	if e = restored.Delete("active"); e != nil {
		t.Fatal(e)
	}
	if e = restored.Delete(bad); e != nil {
		t.Fatal(e)
	}
	wire2, e := restored.Marshal(c)
	if e != nil {
		t.Fatal(e)
	}
	defer clear(wire2)
	reopened, e := OpenStore(wire2, c)
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Destroy()
	n, final, e := reopened.Active()
	defer final.Destroy()
	if e != nil || n != "recovered" || final.UserID != 26 {
		t.Fatal("legacy record not preserved")
	}
}

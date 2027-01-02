package session

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestAccountTextCannotChangeSilentlyOnRestart(t *testing.T) {
	type field struct {
		name string
		set  func(*Account, string)
		get  func(Account) string
	}
	cases := []field{
		{"address", func(a *Account, x string) { a.DCs = []DC{{ID: 2, Address: x, Port: 443}} }, func(a Account) string { return a.DCs[0].Address }},
		{"peer kind", func(a *Account, x string) { a.Peers = []Peer{{ID: 7, Kind: x}} }, func(a Account) string { return a.Peers[0].Kind }},
		{"pending phone", func(a *Account, x string) { a.PendingLogin = &PendingLogin{PhoneNumber: x} }, func(a Account) string { return a.PendingLogin.PhoneNumber }},
		{"pending code hash", func(a *Account, x string) { a.PendingLogin = &PendingLogin{CodeHash: x} }, func(a Account) string { return a.PendingLogin.CodeHash }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "state")
			cred := loginTestCredential(t)
			defer cred.Destroy()
			a := testAccount(27)
			defer a.Destroy()
			const valid = "тест-\uFFFD"
			c.set(&a, valid)
			if e := UpdateFile(p, cred, func(s *Store) error { return s.Put("one", a) }); e != nil {
				t.Fatal(e)
			}
			previous, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			defer clear(previous)
			bad := string([]byte{0xc3})
			c.set(&a, bad)
			e = UpdateFile(p, cred, func(s *Store) error { return s.Put("one", a) })
			if e != nil && !errors.Is(e, ErrStore) {
				t.Fatal(e)
			}
			loaded, err := LoadFile(p, cred)
			if err != nil {
				t.Fatal(err)
			}
			defer loaded.Destroy()
			b, err := loaded.Get("one")
			if err != nil {
				t.Fatal(err)
			}
			defer b.Destroy()
			if e == nil {
				t.Fatalf("invalid input %x accepted and persisted as %x", bad, c.get(b))
			}
			if c.get(b) != valid {
				t.Fatal("failed update changed valid text")
			}
			next, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			defer clear(next)
			if !bytes.Equal(previous, next) {
				t.Fatal("rejected update replaced previous file")
			}
		})
	}
}

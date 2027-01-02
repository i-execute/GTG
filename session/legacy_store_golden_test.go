package session

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLegacyStoreVersionReadable(t *testing.T) {
	text, err := os.ReadFile("testdata/synthetic-store-v2.b64")
	if err != nil {
		t.Fatal(err)
	}
	wire, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(text)))
	if err != nil {
		t.Fatal(err)
	}
	defer clear(wire)
	checkVersion := func(b []byte, version byte) {
		t.Helper()
		if len(b) < 5 || string(b[:4]) != "GTS2" || b[4] != version {
			t.Fatal("unexpected store format")
		}
	}
	checkVersion(wire, 2)
	credential, err := NewRawCredential(bytes.Repeat([]byte{0x5a}, 32))
	if err != nil {
		t.Fatal(err)
	}
	defer credential.Destroy()
	file := filepath.Join(t.TempDir(), "state")
	if err = os.WriteFile(file, wire, 0600); err != nil {
		t.Fatal(err)
	}
	checkRecords := func(s *Store) {
		t.Helper()
		n, a, e := s.Active()
		if e != nil {
			t.Fatal(e)
		}
		defer a.Destroy()
		if n != "v2-аккаунт" || a.Kind != UserAccount || a.UserID != 937 || a.APIID != 19451 || a.Layer != 130 {
			t.Fatal("active legacy account identity changed")
		}
		if len(a.DCs) != 1 || a.DCs[0] != (DC{ID: 2, Address: "192.0.2.31", Port: 443}) {
			t.Fatal("active legacy data center changed")
		}
		if a.Updates.PTS != 14 || a.Updates.Channels[100] != 12 || a.PendingLogin == nil || a.PendingLogin.CodeHash != "fixture" {
			t.Fatal("active legacy checkpoints changed")
		}
		if !bytes.Equal(a.AuthKey, bytes.Repeat([]byte{0xc3}, 256)) {
			t.Fatal("active legacy key changed")
		}
		b, e := s.Get("reserve")
		if e != nil {
			t.Fatal(e)
		}
		defer b.Destroy()
		if b.Kind != BotAccount || b.UserID != 938 || !bytes.Equal(b.AuthKey, bytes.Repeat([]byte{0xd5}, 256)) {
			t.Fatal("secondary legacy record changed")
		}
	}
	restore, err := LoadFile(file, credential)
	if err != nil {
		t.Fatal(err)
	}
	checkRecords(restore)
	restore.Destroy()
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, wire) {
		t.Fatal("read-only access modified legacy file")
	}
	clear(before)
	if err = UpdateFile(file, credential, func(s *Store) error { checkRecords(s); return nil }); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	checkVersion(after, 3)
	clear(after)
	migrated, err := LoadFile(file, credential)
	if err != nil {
		t.Fatal(err)
	}
	defer migrated.Destroy()
	checkRecords(migrated)
}

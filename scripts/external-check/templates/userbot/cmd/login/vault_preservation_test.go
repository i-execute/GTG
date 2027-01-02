package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/i-execute/GTG-MTProto-template/internal/config"
	"github.com/i-execute/GTG/session"
)

func TestLoginCheckpointPreservesOtherCellAndCredential(t *testing.T) {
	cfg := config.AccountConfig{ID: "owner", VaultPath: filepath.Join(t.TempDir(), "state", "sessions.gts"), VaultKey: "synthetic", SessionName: "previous"}
	first := session.Account{Kind: session.UserAccount, DCID: 2, AuthKey: bytes.Repeat([]byte{7}, 256), UserID: 27}
	defer first.Destroy()
	if err := saveVaultAccount(cfg, first); err != nil {
		t.Fatal(err)
	}
	cfg.SessionName = "new"
	next := session.Account{Kind: session.UserAccount, DCID: 2, AuthKey: bytes.Repeat([]byte{9}, 256), PendingLogin: &session.PendingLogin{CodeHash: "fixture", SentAt: 123}}
	defer next.Destroy()
	if err := saveVaultAccount(cfg, next); err != nil {
		t.Fatal(err)
	}
	c, err := vaultCredential(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Destroy()
	s, err := session.LoadFile(cfg.VaultPath, c)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Destroy()
	n, a, err := s.Active()
	if err != nil {
		t.Fatal(err)
	}
	defer a.Destroy()
	if n != "previous" || a.UserID != 27 {
		t.Errorf("lost previous active cell: %s, %d", n, a.UserID)
	}
	a2, err := s.Get("new")
	if err != nil {
		t.Fatal(err)
	}
	defer a2.Destroy()
	if a2.PendingLogin == nil || a2.PendingLogin.CodeHash != "fixture" {
		t.Error("new cell lost pending login")
	}
	before, err := os.ReadFile(cfg.VaultPath)
	if err != nil {
		t.Fatal(err)
	}
	cfg.VaultKey = "another-synthetic"
	if err = saveVaultAccount(cfg, next); !errors.Is(err, session.ErrStoreAuthentication) {
		t.Errorf("wrong credential got %v", err)
	}
	after, err := os.ReadFile(cfg.VaultPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("wrong credential rewrote the vault")
	}
}

func TestLoginImportRequiresStorageCredential(t *testing.T) {
	dir := t.TempDir()
	cfg := config.AccountConfig{ID: "operator", VaultPath: filepath.Join(dir, "state", "session.gts"), SessionName: "user"}
	input := session.Telethon{DCID: 2, Address: "192.0.2.9", Port: 443, AuthKey: bytes.Repeat([]byte{27}, 256)}
	defer input.Destroy()
	value, err := input.String()
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(dir, "fixture")
	if err = os.WriteFile(source, []byte(value), 0600); err != nil {
		t.Fatal(err)
	}
	if err = runImport(cfg, "telethon", source); err == nil {
		t.Error("import succeeded without a configured vault credential")
	}
	if _, err = os.Stat(cfg.VaultPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("invalid configuration left a vault: %v", err)
	}
}

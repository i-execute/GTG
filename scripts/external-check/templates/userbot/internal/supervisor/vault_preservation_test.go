package supervisor

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/i-execute/GTG-MTProto-template/internal/config"
	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/session"
)

func TestRestorePreservesTestRoutesAndRejectsLateTransport(t *testing.T) {
	w := &AccountWorker{cfg: config.AccountConfig{ID: "test", VaultKey: "fixture", APIHash: "fixture", APIID: 17, VaultPath: filepath.Join(t.TempDir(), "account.gts"), SessionName: "user"}}
	c, err := w.vaultCredential()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Destroy()
	saved := session.Account{Kind: session.UserAccount, Test: true, DCID: 2, DCs: []session.DC{{ID: 2, Address: "2001:db8::1", Port: 443}, {ID: 3, Address: "192.0.2.1", Port: 80}}, AuthKey: bytes.Repeat([]byte{3}, 256), TimeOffset: 51}
	defer saved.Destroy()
	if err = session.UpdateFile(w.cfg.VaultPath, c, func(s *session.Store) error { return s.Put("user", saved) }); err != nil {
		t.Fatal(err)
	}
	cfg, err := w.loadClientConfig()
	if err != nil || !cfg.test || cfg.config.Endpoint != "[2001:db8::1]:443" || len(cfg.dcs) != 2 || cfg.dcs[1] != saved.DCs[1] {
		t.Fatal("restored network/routing changed", err)
	}
	salt := [8]byte{25}
	if err = w.storeTransportState(cfg.config, salt, 9); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(w.cfg.VaultPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, stale := range []client.Config{{DC: 3, AuthKey: saved.AuthKey}, {DC: 2, AuthKey: bytes.Repeat([]byte{8}, 256)}} {
		if err = w.storeTransportState(stale, [8]byte{}, 0); err == nil {
			t.Fatal("late salt was accepted")
		}
	}
	current, err := os.ReadFile(w.cfg.VaultPath)
	if err != nil || !bytes.Equal(original, current) {
		t.Fatal("new state changed after stale write", err)
	}
	s, err := session.LoadFile(w.cfg.VaultPath, c)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Destroy()
	a, err := s.Get("user")
	if err != nil {
		t.Fatal(err)
	}
	defer a.Destroy()
	if a.TimeOffset != 9 || a.ServerSalt != salt || !a.Test {
		t.Fatal("valid same-session checkpoint did not survive")
	}
}

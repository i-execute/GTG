package bot

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/i-execute/GTG-BotAPI-template/internal/config"
	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/session"
)

func TestCheckpointPreservesIndependentCellsAndBotState(t *testing.T) {
	e := &Engine{cfg: config.Config{VaultPath: filepath.Join(t.TempDir(), "state", "session.gts"), VaultKey: "fixture", AppName: "fixture", APIID: 7}}
	c, err := e.vaultCredential()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Destroy()
	bot := session.Account{Kind: session.BotAccount, DCID: 2, DCs: session.ProductionDCs(), AuthKey: bytes.Repeat([]byte{22}, 256), UserID: 132, APIID: 7, Peers: []session.Peer{{ID: 77, Kind: "user"}}, Updates: session.Updates{Seq: 42}}
	defer bot.Destroy()
	other := session.Account{Kind: session.UserAccount, DCID: 2, AuthKey: bytes.Repeat([]byte{33}, 256), UserID: 310}
	defer other.Destroy()
	err = session.UpdateFile(e.cfg.VaultPath, c, func(s *session.Store) error {
		if err := s.Put("other", other); err != nil {
			return err
		}
		return s.Put("bot", bot)
	})
	if err != nil {
		t.Fatal(err)
	}
	e.managed, err = client.DialManaged(client.Config{Endpoint: "127.0.0.1:1", DC: 2, AuthKey: bot.AuthKey, TimeOffset: 10}, nil, client.RetryPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	defer e.managed.Close()
	if err = e.saveVaultState(bot.AuthKey); err != nil {
		t.Fatal(err)
	}
	s, err := session.LoadFile(e.cfg.VaultPath, c)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Destroy()
	n, a, err := s.Active()
	if err != nil {
		t.Fatal(err)
	}
	defer a.Destroy()
	if n != "other" || a.UserID != 310 {
		t.Errorf("other active cell replaced: %q, user %d", n, a.UserID)
	}
	got, err := s.Get("bot")
	if err != nil {
		t.Fatal(err)
	}
	defer got.Destroy()
	if got.TimeOffset != 10 || got.UserID != 132 || got.Updates.Seq != 42 || len(got.Peers) != 1 || got.Peers[0].ID != 77 {
		t.Error("checkpoint changed saved fields outside the transport state")
	}
	before, err := os.ReadFile(e.cfg.VaultPath)
	if err != nil {
		t.Fatal(err)
	}
	e.cfg.VaultKey = "wrong-fixture"
	if err = e.saveVaultState(bot.AuthKey); !errors.Is(err, session.ErrStoreAuthentication) {
		t.Errorf("unrelated credential got %v", err)
	}
	after, err := os.ReadFile(e.cfg.VaultPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("unrelated credential replaced previous checkpoint")
	}
}

func TestBotEndpointsMatchSelectedNetwork(t *testing.T) {
	for dc, want := range map[int]string{1: "149.154.175.10:80", 2: "149.154.167.40:80", 3: "149.154.175.117:80"} {
		got, e := dcEndpoint(dc, true)
		if e != nil || got != want {
			t.Fatalf("test DC%d: %s %v", dc, got, e)
		}
		prod, e := dcEndpoint(dc, false)
		if e != nil || prod == got {
			t.Fatalf("test/production routing not distinct for %d", dc)
		}
	}
	for _, bad := range []int{0, 4, 5, 1000} {
		if _, e := dcEndpoint(bad, true); e == nil {
			t.Errorf("unknown test DC %d accepted", bad)
		}
	}
}
func TestOldBotShutdownCannotRevertNewerSession(t *testing.T) {
	e := &Engine{cfg: config.Config{VaultKey: "fixture", AppName: "fixture", VaultPath: filepath.Join(t.TempDir(), "state")}, selfID: 37}
	c, err := e.vaultCredential()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Destroy()
	oldKey, newKey := bytes.Repeat([]byte{1}, 256), bytes.Repeat([]byte{2}, 256)
	defer clear(oldKey)
	defer clear(newKey)
	account := session.Account{Kind: session.BotAccount, DCID: 2, DCs: session.ProductionDCs(), AuthKey: newKey, UserID: 37, TimeOffset: 700}
	if err = session.UpdateFile(e.cfg.VaultPath, c, func(s *session.Store) error { return s.Put("bot", account) }); err != nil {
		t.Fatal(err)
	}
	e.managed, err = client.DialManaged(client.Config{Endpoint: "127.0.0.1:1", DC: 2, AuthKey: oldKey, TimeOffset: 8}, nil, client.RetryPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	defer e.managed.Close()
	original, err := os.ReadFile(e.cfg.VaultPath)
	if err != nil {
		t.Fatal(err)
	}
	if err = e.saveVaultState(oldKey); err == nil {
		t.Fatal("old process accepted after replacement")
	}
	current, err := os.ReadFile(e.cfg.VaultPath)
	if err != nil || !bytes.Equal(original, current) {
		t.Fatal("newer session was changed", err)
	}
}

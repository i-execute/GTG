package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/i-execute/GTG-MTProto-template/internal/config"
	"github.com/i-execute/GTG/session"
)

func TestSendCodeValidatesExistingStoreBeforeChoosingDC(t *testing.T) {
	cfg := config.AccountConfig{ID: "one", SessionName: "one", DC: 999, APIID: 117, APIHash: "synthetic-api", VaultKey: "one-synthetic", VaultPath: filepath.Join(t.TempDir(), "one")}
	a := session.Account{Kind: session.UserAccount, DCID: 2, AuthKey: bytes.Repeat([]byte{7}, 256)}
	defer a.Destroy()
	if err := saveVaultAccount(cfg, a); err != nil {
		t.Fatal(err)
	}
	err := runSendCode(context.Background(), cfg, "+10000000000", false)
	if err == nil || !strings.Contains(err.Error(), "-force") {
		t.Fatal("imported identity without numeric ID should be retained", err)
	}
	wrong := cfg
	wrong.VaultKey = "other-synthetic"
	for _, force := range []bool{false, true} {
		if e := runSendCode(context.Background(), wrong, "+10000000000", force); !errors.Is(e, session.ErrStoreAuthentication) {
			t.Fatal("wrong storage credential reached DC selection", force, e)
		}
	}
	cfg.SessionName = "new-cell"
	if e := runSendCode(context.Background(), cfg, "+10000000000", false); e == nil || !strings.Contains(e.Error(), "unsupported dc") {
		t.Fatal("missing cell in valid existing container rejected prematurely", e)
	}
}

func TestImportRefusesUnknownFormatAndBoundsID(t *testing.T) {
	dir := t.TempDir()
	cfg := config.AccountConfig{ID: "one", SessionName: "one", VaultKey: "synthetic", VaultPath: filepath.Join(dir, "one")}
	a := session.Telethon{DCID: 2, Address: "192.0.2.1", Port: 443, AuthKey: bytes.Repeat([]byte{3}, 256)}
	defer a.Destroy()
	ss, err := a.String()
	if err != nil {
		t.Fatal(err)
	}
	input := filepath.Join(dir, "fixture")
	if err = os.WriteFile(input, []byte(ss), 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(input, []byte(ss+strings.Repeat(" ", 4097)), 0600); err != nil {
		t.Fatal(err)
	}
	if err = runImport(cfg, "telethon", input); err == nil {
		t.Fatal("oversized input accepted")
	}
	if err = os.WriteFile(input, []byte(ss), 0600); err != nil {
		t.Fatal(err)
	}
	if err = runImport(cfg, "typo", input); err == nil {
		t.Error("unrecognized format was silently parsed as Telethon")
	}
	if _, err = os.Stat(cfg.VaultPath); !errors.Is(err, os.ErrNotExist) {
		t.Error("incorrect format created state")
	}
	if strconv.IntSize > 32 {
		over := int64(math.MaxUint32) + 3
		cfg.APIID = int(over)
		if err = runImport(cfg, "telethon", input); err == nil {
			t.Fatal("API ID truncated to 2")
		}
	}
}

func TestImportCarriesExplicitIDForLegacyPyrogram(t *testing.T) {
	dir := t.TempDir()
	cfg := config.AccountConfig{ID: "one", SessionName: "one", APIID: 77, VaultKey: "synthetic", VaultPath: filepath.Join(dir, "one")}
	raw := make([]byte, 263)
	raw[0] = 2
	copy(raw[2:258], bytes.Repeat([]byte{1}, 256))
	binary.BigEndian.PutUint32(raw[258:262], 17)
	p := filepath.Join(dir, "input")
	if err := os.WriteFile(p, []byte(base64.RawURLEncoding.EncodeToString(raw)), 0600); err != nil {
		t.Fatal(err)
	}
	probe, err := session.ParsePyrogram(base64.RawURLEncoding.EncodeToString(raw))
	if err != nil {
		if e := runImport(cfg, "pyrogram", p); e == nil {
			t.Fatal("template accepted a layout that its pinned parser rejects")
		}
		if _, e := os.Stat(cfg.VaultPath); !errors.Is(e, os.ErrNotExist) {
			t.Fatal("rejected import created a vault", e)
		}
		return
	}
	probe.Destroy()
	if err := runImport(cfg, "pyrogram", p); err != nil {
		t.Fatal(err)
	}
	a, err := loadVaultAccount(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Destroy()
	if a.APIID != 77 || a.UserID != 17 {
		t.Fatal("legacy import lost configured ID or identity", a.APIID, a.UserID)
	}
}

func TestPendingCheckpointDoesNotReplaceNewlyCommittedCell(t *testing.T) {
	cfg := config.AccountConfig{ID: "one", SessionName: "one", APIID: 11, APIHash: "synthetic-api", VaultKey: "synthetic", VaultPath: filepath.Join(t.TempDir(), "one")}
	if err := checkLoginDestination(cfg, false); err != nil {
		t.Fatal(err)
	}
	first := session.Account{Kind: session.UserAccount, DCID: 2, AuthKey: bytes.Repeat([]byte{7}, 256), UserID: 31}
	defer first.Destroy()
	if err := saveVaultAccount(cfg, first); err != nil {
		t.Fatal(err)
	}
	pending := session.Account{Kind: session.UserAccount, DCID: 2, AuthKey: bytes.Repeat([]byte{8}, 256), PendingLogin: &session.PendingLogin{CodeHash: "fixture", SentAt: 123}}
	defer pending.Destroy()
	before, err := os.ReadFile(cfg.VaultPath)
	if err != nil {
		t.Fatal(err)
	}
	if err = savePendingLogin(cfg, pending, false); err == nil {
		t.Fatal("stale login replaced another save")
	}
	after, err := os.ReadFile(cfg.VaultPath)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("refusal changed existing state", err)
	}
	if err = savePendingLogin(cfg, pending, true); err != nil {
		t.Fatal(err)
	}
	if err = checkLoginDestination(cfg, false); err != nil {
		t.Fatal("explicit pending flow cannot be retried", err)
	}
}

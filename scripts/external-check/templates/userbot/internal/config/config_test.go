package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRandomIPhoneModel(t *testing.T) {
	for range 64 {
		m := RandomIPhoneModel()
		if !strings.HasPrefix(m, "iPhone ") {
			t.Fatalf("unexpected model: %q", m)
		}
	}
}

func TestLoadDotEnvAndExpandAccounts(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	err := os.WriteFile(envPath, []byte(
		"# comment\n"+
			"TEST_GTG_API_ID=223344\n"+
			"export TEST_GTG_API_HASH=\"hash_secret_val\"\n"+
			"TEST_GTG_OWNER=99887766\n"+
			"TEST_GTG_EXISTING=from_file\n",
	), 0o600)
	if err != nil {
		t.Fatalf("write .env: %v", err)
	}
	t.Setenv("TEST_GTG_EXISTING", "from_process")
	for _, k := range []string{"TEST_GTG_API_ID", "TEST_GTG_API_HASH", "TEST_GTG_OWNER"} {
		_ = os.Unsetenv(k)
		t.Cleanup(func() { _ = os.Unsetenv(k) })
	}

	if err := LoadDotEnv(envPath); err != nil {
		t.Fatalf("LoadDotEnv: %v", err)
	}
	if got := os.Getenv("TEST_GTG_EXISTING"); got != "from_process" {
		t.Fatalf("existing env was overwritten: got %q", got)
	}

	accPath := filepath.Join(dir, "accounts.yaml")
	yamlBody := `accounts:
  - id: primary
    enabled: true
    api_id: ${TEST_GTG_API_ID}
    api_hash: "${TEST_GTG_API_HASH}"
    vault_path: "./data/primary.bin"
    vault_key: "${TEST_GTG_VAULT_KEY:-fallback_key}"
    device_model: "random"
    owner_ids: [${TEST_GTG_OWNER}]
`
	if err := os.WriteFile(accPath, []byte(yamlBody), 0o600); err != nil {
		t.Fatalf("write accounts.yaml: %v", err)
	}

	accs, err := LoadAccounts(accPath, 4, time.Second)
	if err != nil {
		t.Fatalf("LoadAccounts: %v", err)
	}
	if len(accs) != 1 {
		t.Fatalf("expected 1 account, got %d", len(accs))
	}
	got := accs[0]
	if got.APIID != 223344 || got.APIHash != "hash_secret_val" || got.VaultKey != "fallback_key" {
		t.Fatalf("unexpected expanded values: %+v", got)
	}
	if len(got.OwnerIDs) != 1 || got.OwnerIDs[0] != 99887766 {
		t.Fatalf("unexpected owner_ids: %+v", got.OwnerIDs)
	}
	if !strings.HasPrefix(got.DeviceModel, "iPhone ") || got.SystemVersion != got.DeviceModel {
		t.Fatalf("expected random iPhone fingerprint, got model=%q sys=%q", got.DeviceModel, got.SystemVersion)
	}

	if err := UpdateAccountPrefix(accPath, "primary", "a2"); err != nil {
		t.Fatalf("UpdateAccountPrefix: %v", err)
	}
	updatedRaw, err := os.ReadFile(accPath)
	if err != nil {
		t.Fatalf("read updated accounts.yaml: %v", err)
	}
	if !strings.Contains(string(updatedRaw), "${TEST_GTG_API_HASH}") {
		t.Fatalf("UpdateAccountPrefix destroyed env placeholder:\n%s", string(updatedRaw))
	}
	if !strings.Contains(string(updatedRaw), `command_prefix: "a2"`) {
		t.Fatalf("UpdateAccountPrefix did not persist prefix:\n%s", string(updatedRaw))
	}
}

func TestAccountsRejectsOverflowingApplicationID(t *testing.T) {
	p := filepath.Join(t.TempDir(), "accounts.yaml")
	if err := os.WriteFile(p, []byte("accounts:\n  - id: one\n    enabled: true\n    api_id: 4294967297\n    api_hash: synthetic\n    vault_path: local.gts\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadAccounts(p, 2, time.Second); err == nil {
		t.Fatal("accepted out-of-range application ID")
	}
}

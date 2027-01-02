package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAccountDefaultsRequireConfiguredEnabledProfile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "accounts.yaml")
	if _, err := resolveAccountDefaults(path, "primary"); err == nil {
		t.Fatal("missing explicit accounts file silently accepted")
	}
	if err := os.WriteFile(path, []byte("accounts: [broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := resolveAccountDefaults(path, "primary"); err == nil {
		t.Fatal("malformed file silently accepted")
	}
	content := "accounts:\n- id: one\n  enabled: true\n  api_id: 17\n  api_hash: fixture-private-marker\n  vault_path: custom.gts\n  session_name: custom\n- id: two\n  enabled: false\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"typo", "two"} {
		if _, err := resolveAccountDefaults(path, id); err == nil || strings.Contains(err.Error(), "fixture-private-marker") {
			t.Fatal("incorrect profile or private value in error", id, err)
		}
	}
	cfg, err := resolveAccountDefaults(path, "one")
	if err != nil || cfg.VaultPath != "custom.gts" || cfg.SessionName != "custom" || cfg.APIID != 17 {
		t.Fatal("selected profile settings not preserved", err)
	}
}
func TestStandaloneAccountDefaultsUseOnlyPrivateLocalName(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, path := range []string{"", "./accounts.yaml"} {
		cfg, err := resolveAccountDefaults(path, "Участник 3")
		if err != nil || cfg.ID != "Участник 3" || cfg.SessionName != cfg.ID || cfg.DC != 2 {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"", " ", ".", "..", "nested/account", `nested\account`, "invalid\x00"} {
		if _, err := resolveAccountDefaults("", name); err == nil {
			t.Error("not a local account name", name)
		}
	}
}

package client

import (
	"testing"

	"github.com/i-execute/GTG/session"
)

func TestConfigFromAccountUsesProductionDCsAndHealsLegacySwappedVault(t *testing.T) {
	key := make([]byte, 256)
	for i := range key {
		key[i] = byte(i + 1)
	}

	// 1. Fresh vault with current ProductionDCs
	freshDC4 := session.Account{
		Kind:    session.BotAccount,
		DCID:    4,
		DCs:     session.ProductionDCs(),
		AuthKey: key,
	}
	cfg, err := ConfigFromAccount(freshDC4, 12345, []byte("hash"))
	if err != nil {
		t.Fatalf("ConfigFromAccount(freshDC4) failed: %v", err)
	}
	if cfg.Endpoint != "149.154.167.91:443" || cfg.DC != 4 {
		t.Fatalf("fresh DC4 endpoint = %s (dc=%d), want 149.154.167.91:443", cfg.Endpoint, cfg.DC)
	}

	// 2. Legacy v0.0.3 vault carrying swapped DC3/DC4 map
	legacyDCs := []session.DC{
		{ID: 1, Address: "149.154.175.50", Port: 443},
		{ID: 2, Address: "149.154.167.51", Port: 443},
		{ID: 3, Address: "149.154.167.91", Port: 443},
		{ID: 4, Address: "149.154.175.100", Port: 443},
		{ID: 5, Address: "91.108.56.130", Port: 443},
	}
	for _, tc := range []struct {
		dc   int32
		want string
	}{
		{1, "149.154.175.50:443"},
		{2, "149.154.167.51:443"},
		{3, "149.154.175.100:443"},
		{4, "149.154.167.91:443"},
		{5, "91.108.56.130:443"},
	} {
		acc := session.Account{
			Kind:    session.UserAccount,
			DCID:    tc.dc,
			DCs:     legacyDCs,
			AuthKey: key,
		}
		got, err := ConfigFromAccount(acc, 12345, []byte("hash"))
		if err != nil {
			t.Fatalf("ConfigFromAccount(legacy DC%d) failed: %v", tc.dc, err)
		}
		if got.Endpoint != tc.want {
			t.Fatalf("legacy DC%d endpoint = %s, want %s", tc.dc, got.Endpoint, tc.want)
		}
	}

	// 3. Test DC or custom non-swapped map must remain untouched
	testAcc := session.Account{
		Kind:    session.UserAccount,
		Test:    true,
		DCID:    3,
		DCs:     legacyDCs,
		AuthKey: key,
	}
	testCfg, err := ConfigFromAccount(testAcc, 12345, []byte("hash"))
	if err != nil {
		t.Fatalf("ConfigFromAccount(test) failed: %v", err)
	}
	if testCfg.Endpoint != "149.154.167.91:443" {
		t.Fatalf("expected test DC map to remain untouched, got %s", testCfg.Endpoint)
	}
}

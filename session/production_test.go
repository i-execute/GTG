package session

import (
	"encoding/base64"
	"encoding/binary"
	"testing"
)

func TestProductionDCsEndpoints(t *testing.T) {
	want := map[int32]string{
		1: "149.154.175.50",
		2: "149.154.167.51",
		3: "149.154.175.100",
		4: "149.154.167.91",
		5: "91.108.56.130",
	}
	dcs := ProductionDCs()
	if len(dcs) != len(want) {
		t.Fatalf("expected %d production DCs, got %d", len(want), len(dcs))
	}
	seen := make(map[int32]bool, len(dcs))
	for _, dc := range dcs {
		addr, ok := want[dc.ID]
		if !ok {
			t.Fatalf("unexpected DC ID %d", dc.ID)
		}
		if dc.Address != addr || dc.Port != 443 {
			t.Fatalf("DC%d = %s:%d, want %s:443", dc.ID, dc.Address, dc.Port, addr)
		}
		seen[dc.ID] = true
	}
	if len(seen) != len(want) {
		t.Fatalf("missing production DCs: got %v", seen)
	}
}

func TestParsePyrogramUsesFixedDC4(t *testing.T) {
	raw := make([]byte, 271)
	raw[0] = 4 // DC4
	binary.BigEndian.PutUint32(raw[1:5], 12345)
	raw[5] = 0 // production
	for i := 6; i < 262; i++ {
		raw[i] = byte(i)
	}
	binary.BigEndian.PutUint64(raw[262:270], 777000)
	raw[270] = 0

	acc, err := ParsePyrogram(base64.RawURLEncoding.EncodeToString(raw))
	if err != nil {
		t.Fatalf("ParsePyrogram failed: %v", err)
	}
	defer acc.Destroy()

	var dc3, dc4 string
	for _, dc := range acc.DCs {
		if dc.ID == 3 {
			dc3 = dc.Address
		} else if dc.ID == 4 {
			dc4 = dc.Address
		}
	}
	if dc3 != "149.154.175.100" || dc4 != "149.154.167.91" {
		t.Fatalf("ParsePyrogram DC3/DC4 mismatch: dc3=%q dc4=%q", dc3, dc4)
	}
}

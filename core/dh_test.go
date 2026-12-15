package core

import (
	"bytes"
	"math/big"
	"testing"
)

func TestDHKnownGroupRoundTrip(t *testing.T) {
	group := KnownDHGroup()
	if err := group.Validate(); err != nil {
		t.Fatalf("known group rejected: %v", err)
	}
	a, gA, err := group.Generate(nil)
	if err != nil {
		t.Fatal(err)
	}
	b, gB, err := group.Generate(nil)
	if err != nil {
		t.Fatal(err)
	}
	sharedA, err := group.SharedFromBytes(gB, a.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	sharedB, err := group.SharedFromBytes(gA, b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(sharedA, sharedB) {
		t.Fatal("shared mismatch")
	}
	if len(sharedA) != DHKeySize {
		t.Fatalf("shared size %d", len(sharedA))
	}
	fingerA, err := AuthorizationKeyID(sharedA)
	if err != nil {
		t.Fatal(err)
	}
	fingerB, err := AuthorizationKeyID(sharedB)
	if err != nil {
		t.Fatal(err)
	}
	if !DHFingerprintMatches(fingerA, fingerB) {
		t.Fatal("fingerprint mismatch")
	}
	t.Logf("dh-roundtrip: shared %d bytes, fingerprint aligned", len(sharedA))
}

func TestDHRejectsTamperedParams(t *testing.T) {
	group := KnownDHGroup()
	composite := new(big.Int).Sub(group.P, big.NewInt(2))
	badPrime := DHGroup{G: big.NewInt(3), P: composite}
	if err := badPrime.Validate(); err == nil {
		t.Fatal("composite p accepted")
	}
	badGen := DHGroup{G: big.NewInt(8), P: group.P}
	if err := badGen.Validate(); err == nil {
		t.Fatal("generator 8 accepted")
	}
	badGenLow := DHGroup{G: big.NewInt(1), P: group.P}
	if err := badGenLow.Validate(); err == nil {
		t.Fatal("generator 1 accepted")
	}
	one := make([]byte, DHKeySize)
	one[DHKeySize-1] = 1
	if _, err := group.ValidatePeer(one); err == nil {
		t.Fatal("g_a = 1 accepted")
	}
	zero := make([]byte, DHKeySize)
	if _, err := group.ValidatePeer(zero); err == nil {
		t.Fatal("g_a = 0 accepted")
	}
	overflow := make([]byte, DHKeySize+1)
	overflow[0] = 1
	if _, err := group.ValidatePeer(overflow); err == nil {
		t.Fatal("g_a >= p accepted")
	}
	small := DHGroup{G: big.NewInt(5), P: big.NewInt(263)}
	if err := small.Validate(); err != nil {
		t.Fatalf("safe prime 263 rejected: %v", err)
	}
	if err := (DHGroup{G: big.NewInt(5), P: big.NewInt(361)}).Validate(); err == nil {
		t.Fatal("composite 361 accepted")
	}
	t.Logf("dh-rejects: composite p, bad generator, g=0/1, g>=p all rejected")
}

func TestDHSmallSubgroupRejected(t *testing.T) {
	group := KnownDHGroup()
	pMinus := new(big.Int).Sub(group.P, big.NewInt(1))
	value := dhPad(pMinus)
	if _, err := group.ValidatePeer(value); err == nil {
		t.Fatal("p-1 accepted")
	}
	subgroup := new(big.Int).Exp(big.NewInt(3), new(big.Int).Rsh(group.P, 1), group.P)
	if subgroup.Cmp(big.NewInt(1)) != 0 {
		t.Fatal("residue assumption broken")
	}
	t.Logf("dh-subgroup: p-1 element rejected, residue check enforced")
}

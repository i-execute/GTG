package session

import (
	"net/netip"

	"github.com/i-execute/GTG/internal/mask"
)

// ProductionDCs returns the standard production DC endpoints of Telegram
// (public infrastructure). It is used only when a session format carries no
// server address (for example Pyrogram strings) or for a fresh bootstrap on
// a phone-migrate retry; configured DC lists remain authoritative when
// present.
func ProductionDCs() []DC {
	return []DC{
		{ID: 1, Address: mask.IP14915417550.String(), Port: 443},
		{ID: 2, Address: mask.IP14915416751.String(), Port: 443},
		{ID: 3, Address: mask.IP149154175100.String(), Port: 443},
		{ID: 4, Address: mask.IP14915416791.String(), Port: 443},
		{ID: 5, Address: mask.IP9110856130.String(), Port: 443},
	}
}

// TestDCs returns the test-network endpoints for imports without an address.
func TestDCs() []DC {
	return []DC{
		{ID: 1, Address: netip.AddrFrom4([4]byte{149, 154, 175, 10}).String(), Port: 80},
		{ID: 2, Address: netip.AddrFrom4([4]byte{149, 154, 167, 40}).String(), Port: 80},
		{ID: 3, Address: netip.AddrFrom4([4]byte{149, 154, 175, 117}).String(), Port: 80},
	}
}

package session_test

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"net/netip"
	"testing"

	"github.com/i-execute/GTG/session"
)

func TestTelethonAddressFamilySurvivesRoundTrip(t *testing.T) {
	for _, name := range []string{"192.0.2.9", "2001:db8::17", "::ffff:192.0.2.9", "::1"} {
		t.Run(name, func(t *testing.T) {
			addr := netip.MustParseAddr(name)
			raw := append([]byte{2}, addr.AsSlice()...)
			raw = binary.BigEndian.AppendUint16(raw, 65535)
			raw = append(raw, bytes.Repeat([]byte{0x39}, 256)...)
			want := "1" + base64.URLEncoding.EncodeToString(raw)
			a, e := session.ParseTelethon(want)
			if e != nil {
				t.Fatal(e)
			}
			defer a.Destroy()
			if got, err := netip.ParseAddr(a.Address); err != nil || got != addr {
				t.Fatalf("address identity changed: got %q; want %s", a.Address, addr)
			}
			got, e := a.String()
			if e != nil || got != want {
				t.Fatal("wire address width changed", e)
			}
		})
	}
}
func TestTelethonDoesNotSilentlyDropIPv6Zones(t *testing.T) {
	value := session.Telethon{DCID: 2, Address: "fe80::1%test0", Port: 443, AuthKey: bytes.Repeat([]byte{2}, 256)}
	defer value.Destroy()
	if _, err := value.String(); err == nil {
		t.Fatal("zoned address accepted by a format without a scope field")
	}
}

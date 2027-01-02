package session_test

import (
	"bytes"
	"testing"

	"github.com/i-execute/GTG/session"
	"github.com/i-execute/GTG/vault"
)

func BenchmarkTelethonVaultIO(b *testing.B) {
	v := vault.New()
	defer v.Destroy()
	fixture := session.Telethon{DCID: 2, Address: "2001:db8::55", Port: 443, AuthKey: bytes.Repeat([]byte{0xab}, 256)}
	defer fixture.Destroy()
	if err := session.StoreTelethon(v, "fixture", fixture); err != nil {
		b.Fatal(err)
	}
	b.Run("store", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if err := session.StoreTelethon(v, "fixture", fixture); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("load", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			out, err := session.LoadTelethon(v, "fixture")
			if err != nil {
				b.Fatal(err)
			}
			out.Destroy()
		}
	})
}
func TestStoredTelethonMatchesExternalStringBytes(t *testing.T) {
	fixture := session.Telethon{DCID: 2, Address: "2001:db8::55", Port: 443, AuthKey: bytes.Repeat([]byte{0xab}, 256)}
	defer fixture.Destroy()
	v := vault.New()
	defer v.Destroy()
	s, err := fixture.String()
	if err != nil {
		t.Fatal(err)
	}
	if err := session.StoreTelethon(v, "fixture", fixture); err != nil {
		t.Fatal(err)
	}
	item, err := v.Get("string-session-fixture")
	if err != nil {
		t.Fatal(err)
	}
	defer item.Destroy()
	data, err := item.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	defer clear(data)
	if string(data) != s {
		t.Fatal("existing string-session bytes changed")
	}
	back, err := session.LoadTelethon(v, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	defer back.Destroy()
	if !bytes.Equal(back.AuthKey, fixture.AuthKey) || back.Address != fixture.Address || back.Port != fixture.Port {
		t.Fatal("stored fields not restored")
	}
}

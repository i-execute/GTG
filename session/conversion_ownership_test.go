package session_test

import (
	"bytes"
	"testing"

	"github.com/i-execute/GTG/session"
)

func TestTelethonAccountConversionsKeepIndependentValues(t *testing.T) {
	key := bytes.Repeat([]byte{92}, 256)
	t0 := session.Telethon{DCID: 2, Address: "2001:db8::17", Port: 443, AuthKey: key}
	encoded, e := t0.String()
	if e != nil {
		t.Fatal(e)
	}
	token := []byte("fixture token")
	a, e := session.ImportTelethon(encoded, 19, token)
	if e != nil {
		t.Fatal(e)
	}
	defer a.Destroy()
	b, e := session.ImportTelethon(encoded, 19, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer b.Destroy()
	again, e := session.ExportTelethon(a)
	if e != nil || again != encoded || !bytes.Equal(a.AuthKey, key) {
		t.Fatal("export modified the input account", e)
	}
	a.AuthKey[0] ^= 1
	a.BotToken[0] ^= 1
	a.Destroy()
	if !bytes.Equal(b.AuthKey, key) || string(token) != "fixture token" {
		t.Fatal("one import changed caller/other import")
	}
	again, e = session.ExportTelethon(b)
	if e != nil || again != encoded {
		t.Fatal("independent export changed", e)
	}
}

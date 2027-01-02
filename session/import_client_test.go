package session_test

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"testing"

	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/session"
)

func TestImportedSessionConfig(t *testing.T) {
	key := bytes.Repeat([]byte{0xae}, 256)
	defer clear(key)
	apiHash := []byte("synthetic API hash")
	t.Run("Pyrogram test bot", func(t *testing.T) {
		raw := make([]byte, 271)
		raw[0], raw[5], raw[270] = 2, 1, 1
		binary.BigEndian.PutUint32(raw[1:5], 12345)
		binary.BigEndian.PutUint64(raw[262:270], 4294967337)
		copy(raw[6:262], key)
		s := base64.RawURLEncoding.EncodeToString(raw)
		clear(raw)
		a, err := session.ParsePyrogram(s)
		if err != nil {
			t.Fatal(err)
		}
		defer a.Destroy()
		config, err := client.ConfigFromAccount(a, int(a.APIID), apiHash)
		if err != nil {
			t.Fatal(err)
		}
		defer clear(config.AuthKey)
		defer clear(config.APIHash)
		if config.Endpoint != "149.154.167.40:80" || config.DC != 2 || !a.Test || a.Kind != session.BotAccount || a.UserID != 4294967337 || !bytes.Equal(config.AuthKey, key) {
			t.Fatal("wrong test-mode client config")
		}
		got, err := a.PyrogramString()
		if err != nil || got != s {
			t.Fatal("Pyrogram interop roundtrip failed", err)
		}
	})
	for _, endpoint := range []struct{ address, want string }{{"192.0.2.1", "192.0.2.1:443"}, {"2001:db8::17", "[2001:db8::17]:443"}} {
		t.Run(endpoint.address, func(t *testing.T) {
			initial := session.Telethon{DCID: 2, Address: endpoint.address, Port: 443, AuthKey: key}
			s, err := initial.String()
			if err != nil {
				t.Fatal(err)
			}
			a, err := session.ImportTelethon(s, 12345, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer a.Destroy()
			config, err := client.ConfigFromAccount(a, int(a.APIID), apiHash)
			if err != nil {
				t.Fatal(err)
			}
			defer clear(config.AuthKey)
			defer clear(config.APIHash)
			if config.Endpoint != endpoint.want || !bytes.Equal(config.AuthKey, key) {
				t.Fatal("wrong imported Telethon client config")
			}
			got, err := session.ExportTelethon(a)
			if err != nil || got != s {
				t.Fatal("Telethon string roundtrip failed", err)
			}
			if _, err = session.ImportTelethon(s, -1, nil); !errors.Is(err, session.ErrStore) {
				t.Fatal("negative API ID was accepted")
			}
		})
	}
}

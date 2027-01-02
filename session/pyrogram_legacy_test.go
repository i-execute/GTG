package session_test

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"testing"

	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/session"
)

func TestUpgradeLegacyPyrogramSessions(t *testing.T) {
	for _, tc := range []struct {
		name      string
		uid       int64
		size      int
		test, bot bool
		address   string
	}{{"user32", 4000000007, 4, false, false, "149.154.167.51:443"}, {"testBot64", 5000000007, 8, true, true, "149.154.167.40:80"}} {
		t.Run(tc.name, func(t *testing.T) {
			raw := make([]byte, 259+tc.size)
			raw[0] = 2
			if tc.test {
				raw[1] = 1
			}
			for i := range 256 {
				raw[2+i] = byte(i)
			}
			if tc.size == 4 {
				binary.BigEndian.PutUint32(raw[258:262], uint32(tc.uid))
			} else {
				binary.BigEndian.PutUint64(raw[258:266], uint64(tc.uid))
			}
			if tc.bot {
				raw[len(raw)-1] = 1
			}
			for _, encoding := range []*base64.Encoding{base64.RawURLEncoding, base64.URLEncoding} {
				incoming := encoding.EncodeToString(raw)
				a, err := session.ParsePyrogram(incoming)
				if err != nil {
					t.Fatal(err)
				}
				defer a.Destroy()
				if a.APIID != 0 || a.UserID != tc.uid || a.Test != tc.test || (a.Kind == session.BotAccount) != tc.bot || !bytes.Equal(a.AuthKey, raw[2:258]) {
					t.Fatal("incorrect legacy import")
				}
				if _, err := a.PyrogramString(); err == nil {
					t.Fatal("legacy export invented an API ID")
				}
				cfg, err := client.ConfigFromAccount(a, 770001, []byte("synthetic API hash"))
				if err != nil || cfg.Endpoint != tc.address {
					t.Fatal("wrong client endpoint", err)
				}
				clear(cfg.AuthKey)
				clear(cfg.APIHash)
				a.APIID = 770001
				s, err := a.PyrogramString()
				if err != nil {
					t.Fatal(err)
				}
				b, err := session.ParsePyrogram(s)
				if err != nil {
					t.Fatal(err)
				}
				defer b.Destroy()
				if b.APIID != 770001 || b.UserID != tc.uid || b.Kind != a.Kind || b.Test != a.Test || !bytes.Equal(b.AuthKey, a.AuthKey) {
					t.Fatal("current-format export lost legacy fields")
				}
			}
		})
	}
}

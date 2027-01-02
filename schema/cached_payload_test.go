package schema

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCachePayloadReadsMatchSizeAndDigest(t *testing.T) {
	dir := t.TempDir()
	s, e := NewDesktop(DesktopOptions{Dir: dir, MaxBytes: 256})
	if e != nil {
		t.Fatal(e)
	}
	data := bytes.Repeat([]byte{0x41}, 251)
	m := tdlibInfo("fixture", data)
	name := "api.tl"
	p := filepath.Join(dir, name)
	good := func() {
		t.Helper()
		got, e := s.readPayload(name, m)
		if e != nil || !bytes.Equal(got, data) {
			t.Fatal(e)
		}
	}
	bad := func(x DesktopFileMeta) {
		t.Helper()
		if _, e := s.readPayload(name, x); e == nil {
			t.Fatal("accepted inconsistent payload")
		}
	}
	if e = os.WriteFile(p, data, 0600); e != nil {
		t.Fatal(e)
	}
	good()
	for _, n := range []int64{-1, 0, 250, 252, 257, 1 << 52} {
		x := m
		x.Size = n
		bad(x)
	}
	for _, content := range [][]byte{data[:249], append(append([]byte(nil), data...), 1), bytes.Repeat([]byte{0x42}, 251)} {
		if e = os.WriteFile(p, content, 0600); e != nil {
			t.Fatal(e)
		}
		bad(m)
	}
	if e = os.WriteFile(p, data, 0600); e != nil {
		t.Fatal(e)
	}
	good()
}

func TestCacheChecksAllThreeTDLibIdentities(t *testing.T) {
	for _, name := range []string{"api.tl", "telegram_api.tl", "mtproto.tl"} {
		t.Run(name, func(t *testing.T) {
			b := lockedTDLibBundle(t)
			st, e := NewTDLib(TDLibOptions{Dir: t.TempDir()})
			if e != nil {
				t.Fatal(e)
			}
			if e = st.Restore(b); e != nil {
				t.Fatal(e)
			}
			x := b.Meta.Files[name]
			x.SHA256 = strings.Repeat("0", 64)
			b.Meta.Files[name] = x
			if e = st.Restore(b); e == nil {
				t.Fatal("restore accepted mismatching source")
			}
			if _, e = st.Load(); e != nil {
				t.Fatal("rejected update clobbered the last valid cache")
			}
			raw, e := json.Marshal(b.Meta)
			if e != nil {
				t.Fatal(e)
			}
			if e = os.WriteFile(filepath.Join(st.dir, "meta.json"), raw, 0600); e != nil {
				t.Fatal(e)
			}
			if _, e = st.Load(); e == nil {
				t.Fatal("disk cache accepted wrong source digest")
			}
		})
	}
}

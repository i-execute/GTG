package schema

import (
	"bytes"
	"context"
	"testing"
)

func TestBundleFileReturnsOnlyRequestedPayload(t *testing.T) {
	store := sourceFixtureStore(t, t.TempDir(), "dddddddddddddddddddddddddddddddddddddddd", 238, 100, "source-file")
	b, e := store.Fetch(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	check := func(b DesktopBundle) {
		t.Helper()
		if got := b.File("api.tl"); !bytes.Equal(got, b.API) {
			t.Fatal("normalized api")
		}
		if got := b.File("mtproto.tl"); !bytes.Equal(got, b.MTProto) {
			t.Fatal("cache mtproto")
		}
		for _, n := range []string{"telegram_api.tl", "mtproto_api.tl"} {
			got := b.File(n)
			lock, e := b.Meta.TDLibLock()
			if e != nil {
				t.Fatal(e)
			}
			if id := lock.Files[n]; int64(len(got)) != id.Size || !matches(got, id.SHA256) {
				t.Errorf("%s bytes are not the source in the published lock", n)
			}
		}
		for _, n := range []string{"", "Version.h", "typo.tl"} {
			if got := b.File(n); got != nil {
				t.Errorf("%q unexpectedly returned %d bytes", n, len(got))
			}
		}
	}
	check(b)
	cached, e := store.Load()
	if e != nil {
		t.Fatal(e)
	}
	check(cached)
	plain := DesktopBundle{API: []byte("api"), MTProto: []byte("mt")}
	if plain.File("telegram_api.tl") != nil || plain.File("mtproto_api.tl") != nil {
		t.Fatal("non-TDLib bundle invented upstream payloads")
	}
	b.API = []byte("wrong-prefix")
	if b.File("telegram_api.tl") != nil {
		t.Fatal("raw source exposed without normalized prefix")
	}
}

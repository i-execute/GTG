package schema

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRestoreRejectsOversizedMetadataBeforeChangingCache(t *testing.T) {
	f := newDesktopFixture(t, testAPITL, testMTPROTO, serveSchema(testAPITL, testMTPROTO, false), nil)
	b, err := f.store.Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	b.Meta.Source = strings.Repeat("x", maxLockSize)
	if err = f.store.Restore(b); err == nil {
		t.Error("written metadata exceeds reader limit")
	}
	snap, err := f.store.Load()
	if err != nil || snap.Meta.Source != "primary" {
		t.Fatalf("unusable cache: err=%v source=%q", err, snap.Meta.Source)
	}
}

func TestRestoreRepairsCorruptPrimary(t *testing.T) {
	f := newDesktopFixture(t, testAPITL, testMTPROTO, serveSchema(testAPITL, testMTPROTO, false), nil)
	b, err := f.store.Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(f.dir, "api.tl"), []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = f.store.Restore(b); err != nil {
		t.Fatal(err)
	}
	got, err := f.store.Load()
	if err != nil || string(got.API) != testAPITL {
		t.Fatalf("restore failed: %v", err)
	}
}

func TestFetchRejectsUnreadableLayerAndEmptySchema(t *testing.T) {
	for _, tc := range []struct{ name, api, mt string }{{"overflow", strings.ReplaceAll(testAPITL, "42", "2147483648"), testMTPROTO}, {"missing MTProto", testAPITL, ""}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newDesktopFixture(t, tc.api, tc.mt, serveSchema(tc.api, tc.mt, false), nil)
			if _, err := f.store.Fetch(context.Background()); err == nil {
				t.Error("accepted a response Restore would reject")
			}
			if _, err := os.Stat(filepath.Join(f.dir, "meta.json")); !os.IsNotExist(err) {
				t.Errorf("bad response wrote metadata: %v", err)
			}
		})
	}
}

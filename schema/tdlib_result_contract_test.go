package schema

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

func TestTDLibMissingRPCResultCannotReplaceWorkingCache(t *testing.T) {
	dir := t.TempDir()
	goodRev := strings.Repeat("3", 40)
	badRev := strings.Repeat("4", 40)
	store := func(rev, result string) *DesktopStore {
		return tdlibContractStore(t, dir, rev, "boolFalse#bc799737 = Bool; boolTrue#997275b5 = Bool; trackedValue#71717171 = TrackedValue; ---functions--- tracked.get#81818181 = "+result+";")
	}
	ctx := context.Background()
	good := store(goodRev, "Vector<TrackedValue>")
	first, e := good.Fetch(ctx)
	if e != nil || first.Meta.Commit != goodRev {
		t.Fatal(e)
	}
	for _, missing := range []string{"Missing", "Vector<Missing>", "Vector<Vector<missing.Namespace>>"} {
		if _, e := store(badRev, missing).Fetch(ctx); e == nil {
			t.Errorf("accepted uninhabited method result %s", missing)
		} else if !strings.Contains(e.Error(), "tracked.get") {
			t.Errorf("error does not name broken method: %v", e)
		}
		live, e := good.Load()
		if e != nil || live.Meta.Commit != goodRev {
			t.Fatalf("invalid candidate replaced cache %s: %v", live.Meta.Commit, e)
		}
	}
}

func tdlibContractStore(t *testing.T, dir, rev, source string) *DesktopStore {
	t.Helper()
	s, e := NewTDLib(TDLibOptions{Dir: dir, Revision: rev, Client: &http.Client{Transport: schemaTransport(func(r *http.Request) (*http.Response, error) {
		var src string
		switch filepath.Base(r.URL.Path) {
		case "Version.h":
			src = fmt.Sprintf("constexpr int32 MTPROTO_LAYER = %d;", BuiltinLayer())
		case "telegram_api.tl":
			src = source
		case "mtproto_api.tl":
			src = "pong#347773c5 msg_id:long ping_id:long = Pong;"
		}
		return &http.Response{Request: r, Header: make(http.Header), StatusCode: 200, Body: io.NopCloser(strings.NewReader(src))}, nil
	})}})
	if e != nil {
		t.Fatal(e)
	}
	return s
}

func TestTDLibMissingFieldTypeCannotReplaceWorkingCache(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	goodRev, badRev := strings.Repeat("3", 40), strings.Repeat("4", 40)
	const api = "item#71717171 = Item; holder#91919191 flags:# value:%s = Holder; ---functions--- tracked.get#81818181 flags:# requested:%s = Holder;"
	good := tdlibContractStore(t, dir, goodRev, fmt.Sprintf(api, "flags.1?Vector<Item>", "flags.0?Vector<Item>"))
	if _, e := good.Fetch(ctx); e != nil {
		t.Fatal(e)
	}
	for _, v := range []struct{ field, argument, owner string }{
		{"Missing", "Item", "holder.value"},
		{"flags.1?Vector<missing.Type>", "Item", "holder.value"},
		{"Item", "flags.0?Vector<Vector<Missing>>", "tracked.get.requested"},
	} {
		candidate := tdlibContractStore(t, dir, badRev, fmt.Sprintf(api, v.field, v.argument))
		if _, e := candidate.Fetch(ctx); e == nil {
			t.Errorf("broken field reference %s accepted", v.owner)
		} else if !strings.Contains(e.Error(), v.owner) {
			t.Errorf("error %v does not identify %s", e, v.owner)
		}
		b, e := good.Load()
		if e != nil || b.Meta.Commit != goodRev {
			t.Fatalf("working revision replaced: %s, %v", b.Meta.Commit, e)
		}
	}
}

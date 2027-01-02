package client

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/i-execute/GTG/schema"
)

func TestIndependentlyCompiledTDLibObservationReusedAndPersisted(t *testing.T) {
	ctx := context.Background()
	rev := strings.Repeat("a", 40)
	fresh := func() (*schema.Loader, *schema.DesktopStore) {
		s, e := schema.NewTDLib(schema.TDLibOptions{Dir: t.TempDir(), Revision: rev, Client: &http.Client{Transport: liveSchemaTransport(func(r *http.Request) (*http.Response, error) {
			var body string
			switch path.Base(r.URL.Path) {
			case "Version.h":
				body = fmt.Sprintf("constexpr int32 MTPROTO_LAYER = %d;", schema.BuiltinLayer()+1)
			case "telegram_api.tl":
				body = "boolFalse#bc799737 = Bool;"
			case "mtproto_api.tl":
				body = "boolTrue#997275b5 = Bool;"
			default:
				return nil, fmt.Errorf("unexpected %s", r.URL.Path)
			}
			return &http.Response{Request: r, StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
		})}})
		if e != nil {
			t.Fatal(e)
		}
		l, e := schema.NewLoader(schema.LoaderOptions{Mode: schema.ModeTrack, Store: s, Validation: schema.ValidateOptions{MinDeclarations: 1, MinCRCRatio: 0.9}})
		if e != nil {
			t.Fatal(e)
		}
		return l, s
	}
	type subject interface {
		schema.Target
		currentSnapshot() *publishedSchema
		applyResolved(context.Context, *schema.Accepted, bool) (*schema.Accepted, error)
	}
	for _, item := range []struct {
		name string
		tgt  subject
	}{{"native", new(Client)}, {"managed", &Managed{session: new(Client)}}} {
		t.Run(item.name, func(t *testing.T) {
			first, _ := fresh()
			a, e := first.Apply(ctx, item.tgt)
			if e != nil {
				t.Fatal(e)
			}
			before := item.tgt.currentSnapshot()
			if a.Meta.Commit != rev {
				t.Fatal("not a live fixture", a.Report)
			}
			second, disk := fresh()
			b, e := second.Apply(ctx, item.tgt)
			if e != nil {
				t.Fatal(e)
			}
			after := item.tgt.currentSnapshot()
			if !b.Meta.FetchedAt.After(a.Meta.FetchedAt) {
				t.Fatalf("test needs two distinct observations: %v %v", a.Meta.FetchedAt, b.Meta.FetchedAt)
			}
			if b.Registry != a.Registry || after.Registry != before.Registry || after.Epoch != before.Epoch {
				t.Fatal("same bytes forced new registry/handshake")
			}
			if !after.revision.observed.Equal(b.Meta.FetchedAt) {
				t.Errorf("runtime ignored a later verified observation: %v != %v", after.revision.observed, b.Meta.FetchedAt)
			}
			cached, e := disk.Load()
			if e != nil || cached.Meta.Commit != rev {
				t.Errorf("verified matching source was not published to second cache: %v", e)
			}
			if second.Current().Registry != b.Registry {
				t.Error("verified matching source missing from second loader")
			}
			if m, ok := item.tgt.(*Managed); ok {
				native := m.session.(*Client)
				if !native.currentSnapshot().revision.observed.Equal(after.revision.observed) {
					t.Fatal("native / managed observations diverged")
				}
			}
			impossible := *b
			impossible.Meta = b.Meta
			impossible.Meta.FetchedAt = b.Meta.FetchedAt.Add(time.Second)
			impossible.Meta.Files = make(map[string]schema.DesktopFileMeta)
			for k, v := range b.Meta.Files {
				impossible.Meta.Files[k] = v
			}
			v := impossible.Meta.Files["Version.h"]
			v.SHA256 = strings.Repeat("0", 64)
			impossible.Meta.Files["Version.h"] = v
			_, e = item.tgt.applyResolved(ctx, &impossible, false)
			if e != nil {
				t.Fatal(e)
			}
			if !item.tgt.currentSnapshot().revision.observed.Equal(after.revision.observed) {
				t.Error("same commit with different Version.h accepted as latest")
			}
			older := *b
			older.Meta = b.Meta
			older.Meta.Commit = strings.Repeat("b", 40)
			older.Meta.FetchedAt = a.Meta.FetchedAt
			older.Meta.Files = make(map[string]schema.DesktopFileMeta)
			for k, v := range b.Meta.Files {
				v.URL = strings.Replace(v.URL, rev, older.Meta.Commit, 1)
				older.Meta.Files[k] = v
			}
			status, e := item.tgt.applyResolved(ctx, &older, false)
			if e != nil || status.Meta.Commit == older.Meta.Commit || item.tgt.currentSnapshot().revision.commit != rev {
				t.Errorf("older source advertised on identical schema: %v %v", status.Report, e)
			}
			wrongLayer := *b
			wrongLayer.Layer++
			wrongLayer.Meta = b.Meta
			wrongLayer.Meta.Layer++
			wrongLayer.Meta.FetchedAt = b.Meta.FetchedAt.Add(2 * time.Second)
			_, e = item.tgt.applyResolved(ctx, &wrongLayer, true)
			if e != nil || item.tgt.currentSnapshot().Layer != b.Layer {
				t.Error("one immutable commit changed layer", e)
			}

		})
	}
}

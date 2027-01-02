package runtime

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/i-execute/GTG/botapi"
	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/updates"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

func TestHTMLUserMentionAcrossTransports(t *testing.T) {
	ctx := context.Background()
	f, e := FormatHTML(`A<a href="tg://user?id=42">😀</a>Z`)
	if e != nil || f.Text != "A😀Z" || len(f.Entities) != 1 {
		t.Fatalf("HTML: %+v %v", f, e)
	}
	cache := entities.New()
	cache.Put(entities.Entity{Kind: entities.Channel, ID: 42, AccessHash: 800})
	cache.Put(entities.Entity{Kind: entities.User, ID: 11, AccessHash: 78})
	store, _ := updates.New(updates.Snapshot{})
	c := &fakeMTProtoCaller{}
	a, e := NewMTProtoAdapter(c, store, cache, time.Second)
	if e != nil {
		t.Fatal(e)
	}
	if e := a.Send(ctx, 11, f); !errors.Is(e, ErrFormat) || len(c.calls) != 0 {
		t.Fatalf("unresolved mention made RPC: %v", e)
	}
	cache.Put(entities.Entity{Kind: entities.User, ID: 42, AccessHash: 79, Min: true})
	if e := a.Send(ctx, 11, f); !errors.Is(e, ErrFormat) || len(c.calls) != 0 {
		t.Fatalf("min mention made RPC: %v", e)
	}
	cache.Put(entities.Entity{Kind: entities.User, ID: 42, AccessHash: 79})
	if e := a.Send(ctx, 11, f); e != nil {
		t.Fatal(e)
	}
	native, e := f.MTProtoEntitiesWithCache(cache)
	if e != nil || len(native) != 1 {
		t.Fatal(e, native)
	}
	b, e := schema.Builtin().Encode(native[0])
	if e != nil || hex.EncodeToString(b) != "c9688e200100000002000000c65811f22a000000000000004f00000000000000" {
		t.Fatalf("mention wire %x %v", b, e)
	}
	type item struct {
		Type   string          `json:"type"`
		URL    string          `json:"url"`
		Offset int             `json:"offset"`
		Length int             `json:"length"`
		User   json.RawMessage `json:"user"`
	}
	var received struct {
		Text     string `json:"text"`
		Entities []item `json:"entities"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if e := json.NewDecoder(r.Body).Decode(&received); e != nil {
			t.Error(e)
		}
		io.WriteString(w, `{"ok":true,"result":{}}`)
	}))
	defer server.Close()
	api, e := botapi.New("test", botapi.WithBaseURL(server.URL))
	if e != nil {
		t.Fatal(e)
	}
	defer api.Close()
	bot, e := NewClient(WithTransport(TransportBotAPI), WithBotAPI(api), WithRouter(NewRouter()))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = bot.Send(ctx, 11, f); e != nil {
		t.Fatal(e)
	}
	if received.Text != f.Text || !reflect.DeepEqual(received.Entities, []item{{Type: "text_link", URL: "tg://user?id=42", Offset: 1, Length: 2}}) {
		t.Fatal(received)
	}
}

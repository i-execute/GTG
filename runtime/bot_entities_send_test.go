package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/i-execute/GTG/botapi"
)

func TestBotSendPreservesEntityPayload(t *testing.T) {
	var calls atomic.Int32
	got := make(chan botapi.Object, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var obj botapi.Object
		e := json.NewDecoder(r.Body).Decode(&obj)
		if e != nil {
			t.Error(e)
		}
		select {
		case got <- obj:
		default:
		}
		io.WriteString(w, `{"ok":true,"result":true}`)
	}))
	defer srv.Close()
	api, e := botapi.New("test", botapi.WithBaseURL(srv.URL))
	if e != nil {
		t.Fatal(e)
	}
	defer api.Close()
	c, e := NewClient(WithTransport(TransportBotAPI), WithBotAPI(api), WithRouter(NewRouter()))
	if e != nil {
		t.Fatal(e)
	}
	msg := decodeBot(t, `{"message_id":2,"date":1,"chat":{"id":2,"type":"private"},"text":"😀ABC","entities":[{"type":"text_mention","offset":0,"length":2,"user":{"id":9007199254740,"is_bot":false,"first_name":"A\u006e\u006e\u0061","username":"anna"}},{"type":"text_link","offset":2,"length":1,"url":"https:\/\/example.invalid\/a"},{"type":"custom_emoji","offset":3,"length":1,"custom_emoji_id":"123"},{"type":"date_time","offset":4,"length":1,"unix_time":1234567890,"date_time_format":"t"}]}`)
	if _, e := c.Send(context.Background(), 2, FormattedText{Text: msg.Text.String(), Entities: msg.Entities}); e != nil {
		t.Fatal(e)
	}
	obj := <-got
	arr, ok := obj.Array("entities")
	if !ok || len(arr) != 4 {
		t.Fatalf("wire %v", obj)
	}
	var items []botapi.Object
	for _, it := range arr {
		var item botapi.Object
		if e := json.Unmarshal(it, &item); e != nil {
			t.Fatal(e)
		}
		items = append(items, item)
	}
	user, _ := items[0].Object("user")
	id, _ := user.Int64("id")
	name, _ := user.String("first_name")
	username, _ := user.String("username")
	if id != 9007199254740 || name != "Anna" || username != "anna" {
		t.Fatalf("lost mention: %s", obj["entities"])
	}
	if url, _ := items[1].String("url"); url != "https://example.invalid/a" {
		t.Fatalf("URL %q", url)
	}
	if id, _ := items[2].String("custom_emoji_id"); id != "123" {
		t.Fatal(id)
	}
	if stamp, _ := items[3].Int64("unix_time"); stamp != 1234567890 {
		t.Fatalf("lost new entity fields: %s", obj["entities"])
	}
	for _, ent := range []Entity{{Type: "bold", Offset: 1, Length: 1}, {Type: "text_mention", Offset: 0, Length: 2}, {Type: "custom_emoji", Offset: 0, Length: 2}, {Type: "text_link", Offset: 0, Length: 2}} {
		if _, e := c.Send(context.Background(), 2, FormattedText{Text: "😀", Entities: []Entity{ent}}); !errors.Is(e, ErrFormat) {
			t.Fatalf("invalid %+v: %v", ent, e)
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("invalid requests reached HTTP: %d", calls.Load())
	}
}

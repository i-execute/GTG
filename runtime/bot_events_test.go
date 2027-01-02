package runtime

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/i-execute/GTG/botapi"
)

func TestBotEventFilterSupportsEveryPublicUpdateField(t *testing.T) {
	spec := reflect.TypeOf(botapi.Update{})
	for f := range spec.NumField() {
		name := strings.Split(spec.Field(f).Tag.Get("json"), ",")[0]
		if name == "update_id" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			b := []byte(fmt.Sprintf(`{"update_id":4,"%s":{"extra":9007199254740993}}`, name))
			u, e := DecodeBotUpdate(b)
			if e != nil {
				t.Fatal(e)
			}
			var v struct{ Extra int64 }
			if !BotEvent(name)(u) || u.DecodeBotEvent(name, &v) != nil || v.Extra != 9007199254740993 {
				t.Fatal(name, v)
			}
			r, ok := u.BotEvent(name)
			if !ok {
				t.Fatal(name)
			}
			clear(b)
			if string(r) != `{"extra":9007199254740993}` {
				t.Fatalf("borrowed raw: %q", r)
			}
		})
	}
	u, e := DecodeBotUpdate([]byte(`{"update_id":3,"known":null,"fu\u0074ure":{"key":"value"}}`))
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"", "known", "update_id", "missing"} {
		if BotEvent(name)(u) {
			t.Fatal(name)
		}
	}
	if !BotEvent("future")(u) {
		t.Fatal("escaped future event not matched")
	}
	u.Transport = TransportMTProto
	if BotEvent("future")(u) {
		t.Fatal("other transport matched")
	}
}

func TestBotEventRealWebhookRoutesFutureAndGuestSeparately(t *testing.T) {
	r := NewRouter()
	api, e := botapi.New("test")
	if e != nil {
		t.Fatal(e)
	}
	client, e := NewClient(WithTransport(TransportBotAPI), WithBotAPI(api), WithRouter(r))
	if e != nil {
		t.Fatal(e)
	}
	events := make(chan string, 4)
	owned := make(chan json.RawMessage, 2)
	_, e = r.Handle(0, 0, func(_ context.Context, u Update) error {
		var m botapi.Message
		if e := u.DecodeBotEvent("guest_message", &m); e != nil {
			return e
		}
		if m.MessageID != 99 || m.Chat.ID != 73 {
			return fmt.Errorf("wrong message %v", m)
		}
		events <- "guest"
		return nil
	}, BotEvent("guest_message"))
	if e != nil {
		t.Fatal(e)
	}
	_, e = r.Handle(0, 0, func(_ context.Context, u Update) error {
		event, ok := u.BotEvent("future_message")
		if !ok {
			return ErrUpdate
		}
		owned <- event
		events <- "future"
		return nil
	}, BotEvent("future_message"))
	if e != nil {
		t.Fatal(e)
	}
	h, e := client.WebhookHandler()
	if e != nil {
		t.Fatal(e)
	}
	s := httptest.NewServer(h)
	defer s.Close()
	for i, wire := range []string{`{"update_id":700,"guest_message":{"message_id":99,"chat":{"id":73},"date":1}}`, `{"update_id":701,"future_message":{"v":1}}`, `{"update_id":702,"unknown_message":{"v":2}}`} {
		response, e := s.Client().Post(s.URL, "application/json", strings.NewReader(wire))
		if e != nil {
			t.Fatal(e)
		}
		io.Copy(io.Discard, response.Body)
		response.Body.Close()
		if response.StatusCode != 204 {
			t.Fatalf("%d: %s", i, response.Status)
		}
	}
	if len(events) != 2 || <-events != "guest" || <-events != "future" {
		t.Fatal("wrong webhook routes")
	}
	if !bytes.Equal(<-owned, []byte(`{"v":1}`)) {
		t.Fatal("raw did not survive webhook release")
	}
}

package runtime

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/i-execute/GTG/botapi"
)

type captureBotRequest func(*http.Request) (*http.Response, error)

func (f captureBotRequest) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }
func capturedClient(t *testing.T, capture func(*http.Request)) *Client {
	t.Helper()
	b, err := botapi.New("fixture", botapi.WithHTTPClient(&http.Client{Transport: captureBotRequest(func(req *http.Request) (*http.Response, error) {
		capture(req)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true,"result":true}`)), Header: make(http.Header), Request: req}, nil
	})}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Close() })
	c, err := NewClient(WithTransport(TransportBotAPI), WithBotAPI(b), WithRouter(NewRouter()))
	if err != nil {
		t.Fatal(err)
	}
	return c
}
func TestTelegramCallbackActorIsInteractor(t *testing.T) {
	u, e := DecodeBotUpdate([]byte(`{"update_id":1,"callback_query":{"id":"2","from":{"id":12,"first_name":"Reader","is_bot":false},"message":{"message_id":10,"date":1,"chat":{"id":90,"type":"group"},"from":{"id":23,"first_name":"Writer","is_bot":true}}}}`))
	if e != nil {
		t.Fatal(e)
	}
	if u.UserID() != 12 || !UserID(12)(u) || UserID(23)(u) {
		t.Fatalf("unexpected callback actor %d", u.UserID())
	}
}
func TestTelegramOfficialReactionShape(t *testing.T) {
	u, e := DecodeBotUpdate([]byte(`{"update_id":1,"message_reaction":{"chat":{"id":90,"type":"group"},"message_id":12,"user":{"id":42,"is_bot":false,"first_name":"U"},"date":1,"old_reaction":[],"new_reaction":[{"type":"emoji","emoji":"♥"},{"type":"custom_emoji","custom_emoji_id":"739"},{"type":"paid"}]}}`))
	if e != nil {
		t.Fatal(e)
	}
	if u.Reactions == nil || strings.Join(u.Reactions.Emojis, "|") != "♥|custom|paid" || !ChatID(90)(u) || !UserID(42)(u) {
		t.Fatalf("lost reaction details %#v", u.Reactions)
	}
}
func TestTelegramCustomEmojiSurvivesSend(t *testing.T) {
	text, e := FormatHTML(`a<tg-emoji emoji-id="742">😀</tg-emoji>`)
	if e != nil {
		t.Fatal(e)
	}
	c := capturedClient(t, func(req *http.Request) {
		var p struct {
			Entities []struct {
				ID     string `json:"custom_emoji_id"`
				Type   string `json:"type"`
				Offset int    `json:"offset"`
				Length int    `json:"length"`
			}
		}
		if err := json.NewDecoder(req.Body).Decode(&p); err != nil {
			t.Fatal(err)
		}
		if len(p.Entities) != 1 || p.Entities[0].ID != "742" || p.Entities[0].Offset != 1 || p.Entities[0].Length != 2 {
			t.Fatalf("wrong Bot API entity: %+v", p.Entities)
		}
	})
	if _, err := c.Send(context.Background(), 9, text); err != nil {
		t.Fatal(err)
	}
	tlents, err := text.MTProtoEntities()
	if err != nil || len(tlents) != 1 {
		t.Fatalf("MTProto entity lost: %v", err)
	}
}
func TestTelegramCallbackLengthAndEmptyInline(t *testing.T) {
	c := capturedClient(t, func(req *http.Request) {
		if strings.HasSuffix(req.URL.Path, "answerInlineQuery") {
			var p struct {
				Results json.RawMessage `json:"results"`
			}
			if err := json.NewDecoder(req.Body).Decode(&p); err != nil || string(p.Results) != "[]" {
				t.Fatalf("inline results = %s, err %v", p.Results, err)
			}
		}
	})
	if _, err := c.AnswerCallback(context.Background(), Bytes("q"), strings.Repeat("я", 200), false); err != nil {
		t.Fatal(err)
	}
	if _, err := c.AnswerCallback(context.Background(), Bytes("q"), strings.Repeat("я", 201), false); err == nil {
		t.Fatal("long callback accepted")
	}
	if _, err := c.AnswerInline(context.Background(), Bytes("q"), nil, 0); err != nil {
		t.Fatal(err)
	}
}

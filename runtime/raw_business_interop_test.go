package runtime

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/i-execute/GTG/botapi"
	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/updates"
)

type syntheticDifferenceWire struct {
	active   *tl.Schema
	response []byte
	calls    int
}

func (s *syntheticDifferenceWire) ActiveSchema() *tl.Schema { return s.active }
func (s *syntheticDifferenceWire) Call(ctx context.Context, req tl.Dynamic) (tl.Dynamic, error) {
	wire, err := s.active.Encode(req)
	if err != nil {
		return tl.Dynamic{}, err
	}
	ask, unknown, err := s.active.Decode(wire)
	if err != nil || unknown != nil || ask.Name != "updates.getDifference" || ask.Fields["pts"] != int32(12) || ask.Fields["qts"] != int32(40) {
		return tl.Dynamic{}, errors.New("unexpected recovery request")
	}
	s.calls++
	reply, unknown, err := s.active.Decode(s.response)
	if unknown != nil {
		return tl.Dynamic{}, errors.New("response schema mismatch")
	}
	return reply, err
}

func TestRawBusinessAndFutureTLUpdatesSurviveFailureAndRestart(t *testing.T) {
	ds := schema.Builtin().Declarations()
	ds = append(ds, tl.Declaration{Name: "updateFutureBusinessState", Constructor: 0x28d9ddbc, Result: "Update", Fields: []tl.Field{{Name: "flags", Type: "#", Flag: -1}, {Name: "connection_id", Type: "string", Flag: -1}, {Name: "opaque", Type: "bytes", Flag: -1}, {Name: "nonce", Type: "long", Flag: -1}, {Name: "labels", Type: "flags.1?Vector<string>", Flag: 1}, {Name: "qts", Type: "int", Flag: -1}}})
	s, err := tl.Build(ds)
	if err != nil {
		t.Fatal(err)
	}
	connection := "origin-A"
	peer := retainedValue(t, "peerUser", map[string]any{"user_id": int64(123)})
	m := retainedValue(t, "message", map[string]any{"id": int32(56), "date": int32(12), "peer_id": peer, "message": "business: Ω"})
	events := []tl.Dynamic{
		retainedValue(t, "updateBotBusinessConnect", map[string]any{"connection": retainedValue(t, "botBusinessConnection", map[string]any{"connection_id": connection, "user_id": int64(124), "dc_id": int32(2), "date": int32(12)}), "qts": int32(41)}),
		retainedValue(t, "updateBotNewBusinessMessage", map[string]any{"connection_id": connection, "message": m, "reply_to_message": m, "qts": int32(42)}),
		retainedValue(t, "updateBotEditBusinessMessage", map[string]any{"connection_id": connection, "message": m, "qts": int32(43)}),
		retainedValue(t, "updateBotDeleteBusinessMessage", map[string]any{"connection_id": connection, "peer": peer, "messages": []any{int32(56), int32(57)}, "qts": int32(44)}),
		{Name: "updateFutureBusinessState", Fields: map[string]any{"connection_id": connection, "nonce": int64(9007199254740993), "opaque": []byte{0, 255, 1, 7}, "labels": []any{"", "Ω"}, "qts": int32(45)}},
	}
	raw := make([]any, len(events))
	expected := make([][]byte, len(events))
	for i, v := range events {
		raw[i] = v
		expected[i], err = s.Encode(v)
		if err != nil {
			t.Fatal(err)
		}
	}
	diff := retainedValue(t, "updates.difference", map[string]any{"other_updates": raw, "state": retainedValue(t, "updates.state", map[string]any{"pts": int32(13), "qts": int32(45), "date": int32(15)})})
	body, err := s.Encode(diff)
	if err != nil {
		t.Fatal(err)
	}
	caller := &syntheticDifferenceWire{active: s, response: body}
	state, _ := updates.New(updates.Snapshot{PTS: 12, QTS: 40, Date: 14})
	retry := errors.New("retry raw event")
	for attempt := range 2 {
		a, err := NewMTProtoAdapter(caller, state, entities.New(), 100*time.Millisecond)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		seen := 0
		err = a.OnUnhandled(func(_ context.Context, v tl.Dynamic) error {
			b, e := s.Encode(v)
			if e != nil || seen >= len(events) || !bytes.Equal(b, expected[seen]) {
				return errors.New("raw update not preserved")
			}
			seen++
			if attempt == 0 {
				return retry
			}
			if seen == len(events) {
				cancel()
			}
			return nil
		})
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		err = a.Run(ctx, func(context.Context, Update) error { return errors.New("unscoped typed event leaked") })
		cancel()
		if attempt == 0 {
			if !errors.Is(err, retry) || seen != 1 || state.Snapshot().QTS != 40 {
				t.Fatal(err, seen, state.Snapshot())
			}
		} else if !errors.Is(err, context.Canceled) || seen != len(events) || state.Snapshot().QTS != 45 {
			t.Fatal(err, seen, state.Snapshot())
		}
	}
	if caller.calls != 2 {
		t.Fatal(caller.calls)
	}
}

func TestBusinessWebhookKeepsRawPayloadScopedAcrossRetry(t *testing.T) {
	const connection = "origin-A"
	payloads := map[string]string{
		"business_connection":       `{"id":"origin-A","user":{"id":12},"user_chat_id":13,"date":17,"is_enabled":true}`,
		"business_message":          `{"business_connection_id":"origin-A","message_id":91,"chat":{"id":44},"text":"\u03a9"}`,
		"edited_business_message":   `{"business_connection_id":"origin-A","message_id":91,"chat":{"id":44},"text":"b"}`,
		"deleted_business_messages": `{"business_connection_id":"origin-A","chat":{"id":44},"message_ids":[91,92]}`,
		"future_business_message":   `{"connection_id":"origin-A","n":9007199254740993,"opaque":"AAEC/w==","labels":["","Ω"]}`,
	}
	r := NewRouter()
	api, e := botapi.New("test")
	if e != nil {
		t.Fatal(e)
	}
	defer api.Close()
	c, e := NewClient(WithTransport(TransportBotAPI), WithBotAPI(api), WithRouter(r))
	if e != nil {
		t.Fatal(e)
	}
	called := make(map[string]int)
	owned := make(map[string]json.RawMessage)
	for name := range payloads {
		if _, e := r.Handle(0, 0, func(_ context.Context, u Update) error {
			if u.PrimaryMessage() != nil || u.Kind()&KindMessage != 0 {
				return errors.New("ordinary bot message unexpectedly populated")
			}
			v, ok := u.BotEvent(name)
			if !ok || !bytes.Equal(v, []byte(payloads[name])) {
				return errors.New("raw changed")
			}
			called[name]++
			owned[name] = v
			if name == "future_business_message" {
				var x struct {
					ID string `json:"connection_id"`
					N  int64  `json:"n"`
				}
				if u.DecodeBotEvent(name, &x) != nil || x.N != 9007199254740993 || x.ID != connection {
					return errors.New("precision or scope lost")
				}
				if called[name] == 1 {
					return errors.New("temporary application error")
				}
			}
			return nil
		}, BotEvent(name)); e != nil {
			t.Fatal(e)
		}
	}
	h, e := c.WebhookHandler()
	if e != nil {
		t.Fatal(e)
	}
	server := httptest.NewServer(h)
	defer server.Close()
	send := func(name string) int {
		resp, e := server.Client().Post(server.URL, "application/json", strings.NewReader(`{"update_id":1001,"`+name+`":`+payloads[name]+`}`))
		if e != nil {
			t.Fatal(e)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		return resp.StatusCode
	}
	for _, n := range []string{"business_connection", "business_message", "edited_business_message", "deleted_business_messages", "future_business_message"} {
		if n == "future_business_message" && send(n) != http.StatusInternalServerError {
			t.Fatal(n)
		}
		if send(n) != http.StatusNoContent || string(owned[n]) != payloads[n] {
			t.Fatal(n, called)
		}
	}
	if called["future_business_message"] != 2 || len(called) != len(payloads) {
		t.Fatal(called)
	}
}

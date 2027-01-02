package runtime

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/i-execute/GTG/botapi"
)

func TestBotTextRoutesAreExplicitAndKeepFormatting(t *testing.T) {
	ch := make(chan botapi.Object, 10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var v botapi.Object
		if e := json.NewDecoder(r.Body).Decode(&v); e != nil {
			t.Error(e)
		}
		ch <- v
		w.Write([]byte(`{"ok":true,"result":{"message_id":101}}`))
	}))
	defer srv.Close()
	c, e := NewClient(WithTransport(TransportBotAPI), WithBotAPI(newBotClient(t, srv)), WithRouter(NewRouter()))
	if e != nil {
		t.Fatal(e)
	}
	txt := FormattedText{Text: "A😀", Entities: []Entity{{Type: "bold", Offset: 1, Length: 2}}}
	for _, tc := range []struct{ topic, mid int64 }{{12, 0}, {12, 32}, {1, 0}, {1, 23}, {0, 44}, {12, 12}} {
		var r botapi.Result
		var e error
		if tc.mid == 0 {
			r, e = c.SendToTopic(t.Context(), -1000000000022, tc.topic, txt)
		} else {
			r, e = c.ReplyToMessage(t.Context(), ReplyTarget{ChatID: -1000000000022, MessageID: tc.mid, TopicID: tc.topic}, txt)
		}
		if e != nil || len(r.Raw) == 0 {
			t.Fatal(e, r)
		}
		p := <-ch
		if c, _ := p.Int64("chat_id"); c != -1000000000022 {
			t.Fatal(p)
		}
		fo, _ := p.Array("entities")
		if len(fo) != 1 {
			t.Fatal(p)
		}
		thread, has := p.Int64("message_thread_id")
		if has != (tc.topic > 1) || has && thread != tc.topic {
			t.Fatal(tc, p)
		}
		reply, ok := p.Object("reply_parameters")
		if ok != (tc.mid != 0) {
			t.Fatal(tc, p)
		}
		if ok {
			if id, _ := reply.Int64("message_id"); id != tc.mid || string(reply["allow_sending_without_reply"]) != "false" {
				t.Fatal(tc, p)
			}
		}
	}
	for _, tgt := range []ReplyTarget{{}, {ChatID: 1, MessageID: 1 << 35}, {ChatID: 1, MessageID: 1, TopicID: -1}} {
		if _, e := c.ReplyToMessage(t.Context(), tgt, txt); !errors.Is(e, ErrClient) {
			t.Fatal(tgt, e)
		}
	}
	if _, e := c.SendToTopic(t.Context(), 1, 0, txt); !errors.Is(e, ErrClient) || len(ch) != 0 {
		t.Fatal(e, len(ch))
	}
}
func TestTopicCannotDowngradeToPlainSendWhenSchemaLacksTarget(t *testing.T) {
	a, c := makePinnedRuntime(t, shiftedMediaSchema(t, "messages.sendMessage", map[string]int{"reply_to": -1}))
	if e := a.SendToTopic(t.Context(), 7, 12, Plain("private")); !errors.Is(e, ErrMTProto) || c.bound != 0 {
		t.Fatal(e, c.bound)
	}
	if e := a.ReplyToMessage(t.Context(), ReplyTarget{ChatID: 7, MessageID: 11, TopicID: 12}, Plain("private")); !errors.Is(e, ErrMTProto) || c.bound != 0 {
		t.Fatal(e, c.bound)
	}
}

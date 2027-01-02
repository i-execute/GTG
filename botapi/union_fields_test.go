package botapi

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestUnionNestedIdentity(t *testing.T) {
	body := `{"type":"article","id":"a","title":"A","input_message_content":{"message_text":"field"}}`
	obj := unionObject(t, body)
	got, ok := DecodeInlineQueryResult(obj).(InlineQueryResultArticle)
	if !ok {
		t.Fatalf("article: %T", DecodeInlineQueryResult(obj))
	}
	child, ok := got.InputMessageContent.(InputTextMessageContent)
	if !ok || child.MessageText != "field" {
		t.Fatalf("content=%#v", got.InputMessageContent)
	}
	var direct InlineQueryResultArticle
	if err := json.Unmarshal([]byte(body), &direct); err != nil || !reflect.DeepEqual(direct, got) {
		t.Fatalf("direct=%#v err=%v", direct, err)
	}
	if err := json.Unmarshal([]byte(`{"title":"replacement"}`), &direct); err != nil || direct.InputMessageContent == nil || direct.Title != "replacement" {
		t.Fatalf("reuse %#v %v", direct, err)
	}
	if err := json.Unmarshal([]byte(`{"input_message_content":null}`), &direct); err != nil || direct.InputMessageContent != nil {
		t.Fatalf("explicit null=%#v err=%v", direct, err)
	}
}

func TestUnionUnknownRoundtrip(t *testing.T) {
	body := `{"type":"article","id":"a","title":"A","input_message_content":{"future":17}}`
	obj := unionObject(t, body)
	got, ok := DecodeInlineQueryResult(obj).(InlineQueryResultArticle)
	if !ok {
		t.Fatal("outer lost")
	}
	future, ok := got.InputMessageContent.(UnknownInputMessageContent)
	if !ok {
		t.Fatalf("missing unknown: %#v", got.InputMessageContent)
	}
	obj["input_message_content"][2] = 'X'
	if n, ok := future.Object.Int64("future"); !ok || n != 17 {
		t.Fatal("borrowed input")
	}
	b, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var canonical, want map[string]any
	if json.Unmarshal(b, &canonical) != nil || json.Unmarshal([]byte(body), &want) != nil || !reflect.DeepEqual(canonical, want) {
		t.Fatalf("raw unknown lost: %s", b)
	}
}

func TestUnionDepthBoundAndStrings(t *testing.T) {
	v := []byte(strings.Repeat("[", 257) + "0" + strings.Repeat("]", 257))
	if _, err := decodeObjectUnion(v, DecodeReactionType); !errors.Is(err, errUnionDepth) {
		t.Fatal(err)
	}
	fake, _ := json.Marshal(map[string]string{"type": "future", "literal": strings.Repeat(`[{\"`, 300)})
	if _, err := decodeObjectUnion(fake, DecodeReactionType); err != nil {
		t.Fatal(err)
	}
}

func TestUnionArrayIndependentElements(t *testing.T) {
	var c MessageReactionUpdated
	raw := []byte(`{"old_reaction":[{"type":"emoji","emoji":"x"},null,{"type":"future","raw":6}],"new_reaction":[]}`)
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	if len(c.OldReaction) != 3 || c.NewReaction == nil || len(c.NewReaction) != 0 {
		t.Fatalf("bad sizes %d %v", len(c.OldReaction), c.NewReaction)
	}
	v, ok := c.OldReaction[0].(ReactionTypeEmoji)
	if !ok || v.Emoji != "x" || c.OldReaction[1] != nil {
		t.Fatalf("%#v", c.OldReaction)
	}
	u, ok := c.OldReaction[2].(UnknownReactionType)
	if !ok {
		t.Fatalf("%T", c.OldReaction[2])
	}
	if n, ok := u.Object.Int64("raw"); !ok || n != 6 {
		t.Fatal("future fields lost")
	}
	if err := json.Unmarshal([]byte(`{"old_reaction":42}`), &c); err == nil {
		t.Fatal("invalid array silently accepted")
	}
	if err := json.Unmarshal([]byte(`{"old_reaction":null}`), &c); err != nil || c.OldReaction != nil {
		t.Fatal(err)
	}
}

func TestUnionKeyboardPresenceIsNotForceReply(t *testing.T) {
	for _, flag := range []string{"true", "false"} {
		inline := unionObject(t, `{"inline_keyboard":[],"force_reply":`+flag+`}`)
		if _, ok := DecodeReplyMarkup(inline).(InlineKeyboardMarkup); !ok {
			t.Fatalf("inline %s", flag)
		}
		standard := unionObject(t, `{"keyboard":[],"force_reply":`+flag+`}`)
		if _, ok := DecodeReplyMarkup(standard).(ReplyKeyboardMarkup); !ok {
			t.Fatalf("standard %s", flag)
		}
	}
	for _, raw := range []string{`{"force_reply":false}`, `{"force_reply":null}`, `{"inline_keyboard":[],"keyboard":[]}`} {
		if _, ok := DecodeReplyMarkup(unionObject(t, raw)).(UnknownReplyMarkup); !ok {
			t.Fatalf("ambiguous %s", raw)
		}
	}
}

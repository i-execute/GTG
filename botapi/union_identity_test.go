package botapi

import (
	"encoding/json"
	"reflect"
	"testing"
)

func unionObject(t *testing.T, data string) Object {
	t.Helper()
	var x Object
	if err := json.Unmarshal([]byte(data), &x); err != nil {
		t.Fatal(err)
	}
	return x
}

func TestUnionWireIdentity(t *testing.T) {
	cases := []struct {
		name, wire, want string
		decode           func(Object) any
	}{
		{"cached_audio", `{"type":"audio","id":"a","audio_file_id":"self"}`, "InlineQueryResultCachedAudio", func(o Object) any { return DecodeInlineQueryResult(o) }},
		{"url_audio", `{"type":"audio","id":"a","audio_url":"https://example.invalid/x","title":"A"}`, "InlineQueryResultAudio", func(o Object) any { return DecodeInlineQueryResult(o) }},
		{"url_photo", `{"type":"photo","id":"a","photo_url":"x","thumbnail_url":"p"}`, "InlineQueryResultPhoto", func(o Object) any { return DecodeInlineQueryResult(o) }},
		{"ambiguous_audio", `{"type":"audio","id":"a","audio_file_id":"self","audio_url":"x","title":"A"}`, "UnknownInlineQueryResult", func(o Object) any { return DecodeInlineQueryResult(o) }},
		{"malformed_audio", `{"type":"audio","id":"a","audio_file_id":null}`, "UnknownInlineQueryResult", func(o Object) any { return DecodeInlineQueryResult(o) }},
		{"venue", `{"latitude":1,"longitude":2,"title":"A","address":"B"}`, "InputVenueMessageContent", func(o Object) any { return DecodeInputMessageContent(o) }},
		{"loc", `{"latitude":1,"longitude":2}`, "InputLocationMessageContent", func(o Object) any { return DecodeInputMessageContent(o) }},
		{"both", `{"latitude":1,"longitude":2,"first_name":"x","phone_number":"a"}`, "UnknownInputMessageContent", func(o Object) any { return DecodeInputMessageContent(o) }},
		{"member", `{"status":"member","user":{"id":17}}`, "ChatMemberMember", func(o Object) any { return DecodeChatMember(o) }},
		{"owner", `{"status":"creator","user":{"id":17},"is_anonymous":true}`, "ChatMemberOwner", func(o Object) any { return DecodeChatMember(o) }},
		{"boost", `{"source":"premium","user":{"id":17}}`, "ChatBoostSourcePremium", func(o Object) any { return DecodeChatBoostSource(o) }},
		{"passport", `{"source":"reverse_side","type":"driver_license","file_hash":"hash","message":"m"}`, "PassportElementErrorReverseSide", func(o Object) any { return DecodePassportElementError(o) }},
		{"regular", `{"chat":{"id":17},"message_id":7,"date":150}`, "Message", func(o Object) any { return DecodeMaybeInaccessibleMessage(o) }},
		{"inaccessible", `{"chat":{"id":17},"message_id":7,"date":0}`, "InaccessibleMessage", func(o Object) any { return DecodeMaybeInaccessibleMessage(o) }},
		{"future", `{"status":"newstatus","user":{"id":17}}`, "UnknownChatMember", func(o Object) any { return DecodeChatMember(o) }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			o := unionObject(t, c.wire)
			got := reflect.TypeOf(c.decode(o)).Name()
			if got != c.want {
				t.Fatalf("got %s, want %s", got, c.want)
			}
		})
	}
}

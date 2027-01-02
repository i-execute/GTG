package runtime

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestBotMessageEscapedAttributeKeysMatchJSON(t *testing.T) {
	for _, raw := range []string{
		`{"message_id":1,"chat":{"id":2},"a\\nb":10,"a\nb":20,"not\\a":31}`,
		`{"message_id":1,"chat":{"id":2,"nick\\u0061":3,"nicka":4},"from":{"id":3,"a\\tb":1,"a\tb":2}}`,
		"{\"message_id\":1,\"chat\":{\"id\":2},\"x\xff\xfe\xff\":5}",
	} {
		var want map[string]any
		if err := json.Unmarshal([]byte(raw), &want); err != nil {
			t.Fatal(err)
		}
		m := decodeMessage([]byte(raw))
		if m == nil || !reflect.DeepEqual(m.Attrs, want) {
			t.Fatalf("decoded %#v, want %#v", m, want)
		}
	}
}

func BenchmarkDecodeOwnedBotMessage(b *testing.B) {
	for _, tc := range []struct{ name, wire string }{
		{"private", `{"update_id":1000,"message":{"message_id":100,"date":1770000000,"from":{"id":101,"is_bot":false,"first_name":"Ivan","last_name":"Smith","username":"user123","language_code":"ru"},"chat":{"id":101,"first_name":"Ivan","last_name":"Smith","username":"user123","type":"private"},"text":"/ping"}}`},
		{"group", `{"update_id":1000,"message":{"message_id":101,"date":1770000000,"chat":{"id":-104,"title":"Группа","type":"supergroup"},"from":{"id":102,"is_bot":false,"first_name":"Иван","username":"user456"},"text":"/ping arg","entities":[{"offset":0,"length":5,"type":"bot_command"}]}}`},
	} {
		b.Run(tc.name, func(b *testing.B) {
			wire := []byte(tc.wire)
			b.ReportAllocs()
			for b.Loop() {
				x, e := DecodeBotUpdate(wire)
				if e != nil || x.Message.Attrs == nil {
					b.Fatal(e)
				}
			}
		})
	}
}

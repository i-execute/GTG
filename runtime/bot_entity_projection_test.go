package runtime

import (
	"fmt"
	"strings"
	"testing"
)

func TestBotEntityPresenceAndRaw(t *testing.T) {
	raw := []byte(`[{"type":"bol\u0064","type":"unknown","offset":null,"off\u0073et":4,"length":5,"length":9,"url":"https:\/\/example.org","language":"g\u006f","custom_emoji_id":"123","user":{"id":17,"first_name":"Ivan"},"custom":true}]`)
	got := decodeBotEntitiesValue(raw)
	if len(got) != 1 {
		t.Fatal(got)
	}
	e := got[0]
	if e.Type != "bold" || e.Offset != 0 || e.Length != 5 || e.URL != "https://example.org" || e.Language != "go" || e.User == nil || e.User.ID != 17 || e.CustomEmojiID != "123" || string(e.Raw) != string(raw[1:len(raw)-1]) {
		t.Fatal(e)
	}
}

func BenchmarkDecodeBotEntities(b *testing.B) {
	for _, n := range []int{1, 8, 32} {
		var entities []string
		for i := range n {
			switch i % 3 {
			case 0:
				entities = append(entities, fmt.Sprintf(`{"offset":%d,"length":2,"type":"bold"}`, 2*i))
			case 1:
				entities = append(entities, fmt.Sprintf(`{"type":"text_mention","offset":%d,"length":2,"user":{"id":121,"is_bot":false,"first_name":"Alan"}}`, 2*i))
			case 2:
				entities = append(entities, fmt.Sprintf(`{"type":"text_link","url":"https:\/\/example.org","offset":%d,"length":2}`, 2*i))
			}
		}
		wire := []byte("[" + strings.Join(entities, ",") + "]")
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if got := decodeBotEntitiesValue(wire); len(got) != n {
					b.Fatal(got)
				}
			}
		})
	}
}

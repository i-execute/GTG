package runtime

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestOwnedBotEntityAttributesMirrorJSON(t *testing.T) {
	for _, a := range []string{
		`[]`, `[{"type":"bold","offset":0,"length":2},{"type":"italic","offset":5,"length":2}]`,
		`[{"type":"x","type":"z","custom":false,"id":2.5,"tab":"a\tb","\u0411":"ok"}]`,
		`[null,true,"Ω",4.2,-2.5,{},[],[1,2],{"user":{"id":2,"first_name":"x"}}]`,
		`[{"v":1e9999}]`,
	} {
		raw := []byte(`{"update_id":4,"message":{"message_id":2,"chat":{"id":2},"text":"1234567890","entities":` + a + `}}`)
		u, e := DecodeBotUpdate(raw)
		if e != nil {
			t.Fatal(e)
		}
		var want []any
		before := u.Message.Attrs
		clear(raw)
		if json.Unmarshal([]byte(a), &want) != nil {
			if before != nil {
				t.Fatalf("expected nil: %#v", before)
			}
			continue
		}
		if !reflect.DeepEqual(before["entities"], want) {
			t.Fatalf("%s: %#v != %#v", a, before["entities"], want)
		}
	}
}

func BenchmarkFullMessageEntityAttributes(b *testing.B) {
	for _, x := range []struct {
		name, ent string
		count     int
	}{
		{"none", "", 0}, {"stand", `{"type":"bold","offset":0,"length":2},{"type":"italic","offset":5,"length":2}`, 1},
		{"mixed", `{"type":"text_mention","offset":0,"length":2,"user":{"id":2,"is_bot":false,"first_name":"Anna"}},{"type":"text_link","offset":5,"length":2,"url":"https://example.invalid/path"}`, 1},
		{"many", `{"type":"bold","offset":0,"length":2}`, 32},
	} {
		b.Run(x.name, func(b *testing.B) {
			var es []string
			for range x.count {
				es = append(es, x.ent)
			}
			wire := []byte(`{"update_id":2,"message":{"message_id":2,"date":1770000000,"text":"abcdefghij","chat":{"id":-111,"type":"supergroup","title":"Alpha"},"from":{"id":123,"is_bot":false,"first_name":"Alpha","username":"alpha"},"entities":[` + strings.Join(es, ",") + `]}}`)
			b.ReportAllocs()
			for b.Loop() {
				u, e := DecodeBotUpdate(wire)
				if e != nil || u.Message.Attrs == nil {
					b.Fatal(e)
				}
			}
		})
	}
}

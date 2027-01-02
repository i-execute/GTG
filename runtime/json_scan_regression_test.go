package runtime

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

func TestEscapedJSONFieldSpellingIsEquivalent(t *testing.T) {
	raw := []byte(`{"\u0075pdate_id":1,"m\u0065ssage":{"message_i\u0064":7,"date":2,"ch\u0061t":{"i\u0064":3,"type":"private"},"te\u0078t":"hello"}}`)
	u, e := DecodeBotUpdate(raw)
	if e != nil || u.Message == nil || u.Message.ID != 7 || u.Message.Chat.ID != 3 || u.Message.Text.String() != "hello" {
		t.Fatal(e, u)
	}
}
func TestScanJSONStringEndsAtActualQuote(t *testing.T) {
	for _, s := range []string{"", "x", `"closing"`, "two\\\\slashes", "three\\\\\\end", "A😀", "multiple\nlines", strings.Repeat(`xx\"a`, 30)} {
		q, _ := json.Marshal(s)
		data := append(bytes.Clone(q), ',', '"', 'b', '"')
		e, ok := scanString(data, 0)
		if !ok || e != len(q) {
			t.Fatalf("json=%s end=%d want=%d", q, e, len(q))
		}
	}
}
func BenchmarkEventStringBoundary(b *testing.B) {
	cases := []struct{ name, word string }{{"key", "update_id"}, {"ordinary", strings.Repeat("a", 80)}, {"long", strings.Repeat("a", 4096)}, {"escapes", strings.Repeat(`x"\`, 20)}, {"cyrillic", "Поддержка пишет ответ"}}
	for _, item := range cases {
		b.Run(item.name, func(b *testing.B) {
			q, _ := json.Marshal(item.word)
			b.ReportAllocs()
			for b.Loop() {
				if i, k := scanString(q, 0); !k || i != len(q) {
					b.Fatal(i)
				}
			}
		})
	}
}
func BenchmarkNativeEventDispatchDecode(b *testing.B) {
	for _, n := range []int{8, 512, 4096} {
		text := strings.Repeat("a", n)
		s, _ := json.Marshal(text)
		raw := []byte(`{"update_id":5,"message":{"message_id":12,"from":{"id":14,"first_name":"Ivan"},"date":6,"chat":{"id":2,"type":"private"},"text":` + string(s) + `}}`)
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				u, e := DecodeBotUpdate(raw)
				if e != nil || len(u.Message.Text) != n {
					b.Fatal(e)
				}
			}
		})
	}
}
func FuzzCanonicalJSONKeyAndStringBoundaries(f *testing.F) {
	for _, s := range []string{"", "quoted \" and \\ slash", "\\\\\\", "\u0000😀", strings.Repeat("a", 900)} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 32768 {
			return
		}
		q, e := json.Marshal(s)
		if e != nil {
			t.Fatal(e)
		}
		end, ok := scanString(q, 0)
		if !ok || end != len(q) {
			t.Fatalf("json string end=%d want=%d", end, len(q))
		}
		var canonical string
		if e := json.Unmarshal(q, &canonical); e != nil {
			t.Fatal(e)
		}
		key, k, ok := scanObjectKey(q, 0)
		if !ok || k != len(q) || string(key) != canonical {
			t.Fatal("escaped key roundtrip")
		}
	})
}

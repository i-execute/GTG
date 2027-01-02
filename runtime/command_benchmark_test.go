package runtime

import (
	"fmt"
	"strings"
	"testing"
)

func TestCommandTokenBoundaries(t *testing.T) {
	f := Command("/start")
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"/start", true}, {"/start@My_Bot 427", true}, {"/start@My_Bot", true}, {"/start\u00a0argument", true}, {"/start\u3000argument", true}, {`/start\nmore`, true}, {`\u002fstart`, true}, {`/s\u0074art@bot extra`, true}, {`/start\u0040bot`, true}, {`/start\u0030`, false}, {"/started", false}, {" /start", false}, {"/", false}, {"not a command", false},
	} {
		if got := f(Update{Message: &Message{Text: Bytes(tc.text)}}); got != tc.want {
			t.Errorf("%q: got %t expected %t", tc.text, got, tc.want)
		}
	}
	if Command("start word")(Update{Message: &Message{Text: Bytes("/start word")}}) {
		t.Error("multiword token matched")
	}
}
func BenchmarkCommandFilter(b *testing.B) {
	cases := []struct{ name, txt string }{{"bare", "/start"}, {"args", "/start@me argument one two"}, {"long", "/start " + strings.Repeat("word ", 800)}, {"notCommand", strings.Repeat("word ", 800)}, {"jsonEscaped", `/s\u0074art\nmore`}, {"unicode", "/start\u3000文章"}}
	f := Command("start")
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			ev := Update{Message: &Message{Text: Bytes(tc.txt)}}
			want := tc.name != "notCommand"
			for b.Loop() {
				if got := f(ev); got != want {
					b.Fatal(fmt.Sprintf("%s: %v", tc.name, got))
				}
			}
		})
	}
}

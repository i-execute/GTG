package runtime

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"
)

func referenceEntityBoundaries(text string, entities []Entity) bool {
	if len(entities) == 0 {
		return true
	}
	if !utf8.ValidString(text) {
		return false
	}
	words := utf16.Encode([]rune(text))
	for _, e := range entities {
		if e.Offset < 0 || e.Length <= 0 || e.Offset > len(words) || e.Length > len(words)-e.Offset {
			return false
		}
		for _, p := range []int{e.Offset, e.Offset + e.Length} {
			if p < len(words) && words[p] >= 0xdc00 && words[p] <= 0xdfff {
				return false
			}
		}
	}
	return true
}

func TestEntityRangesMatchUTF16CodeUnits(t *testing.T) {
	words := []string{"", "a", "Ж", "貓", "😺", "😀🐟", "a😎z漢", "\ufffd\x00😀", strings.Repeat("🧩", 64), "\xff"}
	rng := rand.New(rand.NewSource(414))
	for _, word := range words {
		n := len(utf16.Encode([]rune(word)))
		for i := -1; i <= n+1; i++ {
			for j := -1; j <= n+1; j++ {
				test := []Entity{{Offset: i, Length: j}, {Offset: 0, Length: 1}}
				got := (FormattedText{Text: word, Entities: test}).validEntityRanges()
				if want := referenceEntityBoundaries(word, test); want != got {
					t.Fatalf("%q %v: got %t want %t", word, test, got, want)
				}
			}
		}
	}
	for i := 0; i < 2000; i++ {
		var w strings.Builder
		for j := rng.Intn(80); j >= 0; j-- {
			r := []rune{'A', 'é', '中', '😀', '🐕', '\u200d', '\u0301'}
			w.WriteRune(r[rng.Intn(len(r))])
		}
		word := w.String()
		n := len(utf16.Encode([]rune(word)))
		spans := make([]Entity, 1+rng.Intn(40))
		for j := range spans {
			spans[j] = Entity{Offset: rng.Intn(n + 2), Length: 1 + rng.Intn(n+1)}
		}
		if (FormattedText{Text: word, Entities: spans}).validEntityRanges() != referenceEntityBoundaries(word, spans) {
			t.Fatal(i)
		}
	}
}

func TestEntityRangesValidDenseAndLateBoundaries(t *testing.T) {
	for _, w := range []string{
		"abc" + strings.Repeat("🐕", 4096) + "e",
		"🧩" + strings.Repeat("z", 64000) + "😎",
		strings.Repeat("貓", 128) + "😀" + strings.Repeat("z", 510) + "😎",
	} {
		ends := []int{0}
		for _, r := range w {
			ends = append(ends, ends[len(ends)-1]+utf16.RuneLen(r))
		}
		n := ends[len(ends)-1]
		for _, count := range []int{1, 15, 16, 17, 32, 64, 2048} {
			es := make([]Entity, count)
			for i := range es {
				e := ends[1+i*(len(ends)-2)/count]
				es[i] = Entity{Offset: 0, Length: e}
			}
			f := FormattedText{Text: w, Entities: es}
			if !f.validEntityRanges() {
				t.Fatalf("valid/%d", count)
			}
			for _, bad := range []Entity{{Offset: math.MaxInt, Length: 1}, {Offset: 1, Length: math.MaxInt}, {Offset: n, Length: 1}, {Offset: -1, Length: 1}} {
				es[count-1] = bad
				if f.validEntityRanges() {
					t.Fatalf("bad/%d: %+v", count, bad)
				}
			}
			for i := 1; i < len(ends); i++ {
				if ends[i]-ends[i-1] == 2 {
					es[count-1] = Entity{Offset: ends[i] - 1, Length: 1}
					if f.validEntityRanges() {
						t.Fatalf("split/%d", count)
					}
					break
				}
			}
		}
	}
}

func BenchmarkFormattedUnicodeRanges(b *testing.B) {
	for _, c := range []struct {
		name, word string
		cnt        int
	}{{"ascii-4096", "a", 4096}, {"bmp-4096", "貓", 4096}, {"emoji-32", "😀", 32}, {"emoji-1024", "😺", 1024}, {"mixed-2048", "a😀", 1024}, {"sparse-4096", strings.Repeat("a", 4095) + "😺", 1}} {
		text := strings.Repeat(c.word, c.cnt)
		ends := []int{0}
		for _, r := range text {
			ends = append(ends, ends[len(ends)-1]+utf16.RuneLen(r))
		}
		for _, spans := range []int{1, 8, 64} {
			b.Run(fmt.Sprintf("%s/%d", c.name, spans), func(b *testing.B) {
				f := FormattedText{Text: text, Entities: make([]Entity, spans)}
				for i := range f.Entities {
					a := (len(ends) - 1) * i / (2 * spans)
					z := (len(ends) - 1) * (i + 1) / spans
					if z <= a {
						z = a + 1
					}
					f.Entities[i] = Entity{Offset: ends[a], Length: ends[z] - ends[a]}
				}
				b.ReportAllocs()
				for b.Loop() {
					if !f.validEntityRanges() {
						b.Fatal("bad valid span")
					}
				}
			})
		}
	}
}

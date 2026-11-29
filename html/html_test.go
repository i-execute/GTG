package html

import (
	"testing"

	"github.com/i-execute/GTG/telegram"
	"github.com/i-execute/GTG/tl"
)

func TestParseTelegramHTML(t *testing.T) {
	document, err := Parse(`<b>Hello <i>🌍</i></b> <a href="https://example.com/a?x=1">link</a><br><pre><code class="language-go">fmt.Println(1)</code></pre><blockquote expandable>quote</blockquote>`)
	if err != nil {
		t.Fatal(err)
	}
	if document.Text != "Hello 🌍 link\nfmt.Println(1)quote" || len(document.Entities) != 5 {
		t.Fatalf("document = %#v", document)
	}
	assertEntity(t, document.Entities[0], "messageEntityBold", 0, 8)
	assertEntity(t, document.Entities[1], "messageEntityItalic", 6, 2)
	assertEntity(t, document.Entities[2], "messageEntityTextUrl", 9, 4)
	assertEntity(t, document.Entities[3], "messageEntityPre", 14, 14)
	assertEntity(t, document.Entities[4], "messageEntityBlockquote", 28, 5)
	if document.Entities[2].Fields["url"] != "https://example.com/a?x=1" || document.Entities[3].Fields["language"] != "go" || document.Entities[4].Fields["collapsed"] != true {
		t.Fatalf("entities = %#v", document.Entities)
	}
	for _, entity := range document.Entities {
		encoded, err := telegram.Schema().Encode(entity)
		if err != nil {
			t.Fatalf("encode %s: %v", entity.Name, err)
		}
		decoded, unknown, err := telegram.Schema().Decode(encoded)
		if err != nil || unknown != nil || decoded.Name != entity.Name {
			t.Fatalf("round trip %s: %v %#v", entity.Name, err, unknown)
		}
	}
}

func TestParseLinksAndAliases(t *testing.T) {
	document, err := Parse(`<strong>a</strong><em>b</em><ins>c</ins><del>d</del><span class="tg-spoiler">e</span><code>f</code><a href="tg://user?id=42">g</a><a href="tg://emoji?id=99">h</a>`)
	if err != nil {
		t.Fatal(err)
	}
	if document.Text != "abcdefgh" || len(document.Entities) != 8 {
		t.Fatalf("document = %#v", document)
	}
	want := []string{"messageEntityBold", "messageEntityItalic", "messageEntityUnderline", "messageEntityStrike", "messageEntitySpoiler", "messageEntityCode", "messageEntityMentionName", "messageEntityCustomEmoji"}
	for index, name := range want {
		assertEntity(t, document.Entities[index], name, int32(index), 1)
	}
	if document.Entities[6].Fields["user_id"] != int64(42) || document.Entities[7].Fields["document_id"] != int64(99) {
		t.Fatal("link identifiers mismatch")
	}
}

func TestParseDecodesEntitiesAndUsesUTF16Offsets(t *testing.T) {
	document, err := Parse(`😀 &amp; <u>𐐀&lt;</u>`)
	if err != nil {
		t.Fatal(err)
	}
	if document.Text != "😀 & 𐐀<" || len(document.Entities) != 1 {
		t.Fatalf("document = %#v", document)
	}
	assertEntity(t, document.Entities[0], "messageEntityUnderline", 5, 3)
}

func TestParseRejectsMalformedMarkup(t *testing.T) {
	cases := []string{
		`<b>unclosed`,
		`<b>wrong</i>`,
		`<script>alert(1)</script>`,
		`<a>missing</a>`,
		`<a href="tg://user?id=0">invalid</a>`,
		`<a href="javascript:alert(1)">invalid</a>`,
		`<span class="other">invalid</span>`,
		`<pre><code class="wrong">invalid</code></pre>`,
		`<br class="line">`,
		`<b title="no">x</b>`,
		`<b`,
	}
	for _, input := range cases {
		if _, err := Parse(input); err != ErrHTML {
			t.Fatalf("Parse(%q) error = %v", input, err)
		}
	}
}

func TestParseRejectsLimits(t *testing.T) {
	input := make([]byte, maxInput+1)
	for index := range input {
		input[index] = 'x'
	}
	if _, err := Parse(string(input)); err != ErrLimit {
		t.Fatalf("error = %v", err)
	}
}

func FuzzParse(f *testing.F) {
	f.Add(`<b>text</b>`)
	f.Add(`<a href="tg://user?id=1">😀</a>`)
	f.Fuzz(func(t *testing.T, source string) {
		document, err := Parse(source)
		if err != nil {
			return
		}
		if len(document.Entities) > maxEntities {
			t.Fatal("entity limit bypassed")
		}
		for _, entity := range document.Entities {
			if _, ok := entity.Fields["offset"].(int32); !ok {
				t.Fatal("invalid offset")
			}
			if _, ok := entity.Fields["length"].(int32); !ok {
				t.Fatal("invalid length")
			}
		}
	})
}

func assertEntity(t *testing.T, entity tl.Dynamic, name string, offset, length int32) {
	t.Helper()
	if entity.Name != name || entity.Fields["offset"] != offset || entity.Fields["length"] != length {
		t.Fatalf("entity = %#v, want %s at %d with length %d", entity, name, offset, length)
	}
}

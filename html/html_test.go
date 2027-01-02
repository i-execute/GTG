package html

import (
	"testing"
	"unicode/utf16"

	"github.com/i-execute/GTG/tl"
)

func utf16Len(s string) int32 {
	return int32(len(utf16.Encode([]rune(s))))
}

func assertTelegramEntityInvariants(t *testing.T, doc Document) {
	t.Helper()
	total := utf16Len(doc.Text)
	runes := []rune(doc.Text)
	validBounds := make(map[int32]bool, len(runes)+1)
	var acc int32
	validBounds[0] = true
	for _, r := range runes {
		acc += int32(utf16Width(r))
		validBounds[acc] = true
	}

	for i, ent := range doc.Entities {
		off, okOff := ent.Fields["offset"].(int32)
		ln, okLen := ent.Fields["length"].(int32)
		if !okOff || !okLen {
			t.Fatalf("entity[%d] (%s) missing int32 offset/length: %+v", i, ent.Name, ent.Fields)
		}
		if off < 0 || ln <= 0 || off+ln > total {
			t.Fatalf("entity[%d] (%s) out of bounds: offset=%d length=%d utf16Len=%d text=%q", i, ent.Name, off, ln, total, doc.Text)
		}
		if !validBounds[off] || !validBounds[off+ln] {
			t.Fatalf("entity[%d] (%s) splits surrogate pair: offset=%d end=%d text=%q", i, ent.Name, off, off+ln, doc.Text)
		}
	}

	// Verify no entity sits strictly inside code/pre and no nested blockquote exists
	for i, outer := range doc.Entities {
		oStart := outer.Fields["offset"].(int32)
		oEnd := oStart + outer.Fields["length"].(int32)
		for j, inner := range doc.Entities {
			if i == j {
				continue
			}
			iStart := inner.Fields["offset"].(int32)
			iEnd := iStart + inner.Fields["length"].(int32)
			if iStart >= oStart && iEnd <= oEnd {
				if outer.Name == "messageEntityPre" || outer.Name == "messageEntityCode" {
					t.Fatalf("nested entity %s inside %s: outer=[%d,%d) inner=[%d,%d)", inner.Name, outer.Name, oStart, oEnd, iStart, iEnd)
				}
				if outer.Name == "messageEntityBlockquote" && inner.Name == "messageEntityBlockquote" {
					t.Fatalf("nested blockquote: outer=[%d,%d) inner=[%d,%d)", oStart, oEnd, iStart, iEnd)
				}
			}
		}
	}
}

func sliceByUTF16(text string, offset, length int32) string {
	u := utf16.Encode([]rune(text))
	return string(utf16.Decode(u[offset : offset+length]))
}

func TestParseBlockquoteTrailingNewlineReproducer(t *testing.T) {
	src := "<b>📊 Статистика админов</b>\n\n<blockquote>1. <a href=\"tg://openmessage?user_id=777000\">Пользователь</a> — 15 сообщений\n2. Тест 🚀 — 10 сообщений\n</blockquote>"
	doc, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	assertTelegramEntityInvariants(t, doc)

	if len(doc.Text) == 0 || doc.Text[len(doc.Text)-1] == '\n' {
		t.Fatalf("expected trailing newline to be trimmed from doc.Text, got %q", doc.Text)
	}
	if len(doc.Entities) != 3 {
		t.Fatalf("expected 3 entities (bold, blockquote, textUrl), got %d: %+v", len(doc.Entities), doc.Entities)
	}

	var boldEnt, quoteEnt, linkEnt tl.Dynamic
	for _, e := range doc.Entities {
		switch e.Name {
		case "messageEntityBold":
			boldEnt = e
		case "messageEntityBlockquote":
			quoteEnt = e
		case "messageEntityTextUrl":
			linkEnt = e
		}
	}
	if got := sliceByUTF16(doc.Text, boldEnt.Fields["offset"].(int32), boldEnt.Fields["length"].(int32)); got != "📊 Статистика админов" {
		t.Fatalf("bold slice = %q", got)
	}
	if got := sliceByUTF16(doc.Text, linkEnt.Fields["offset"].(int32), linkEnt.Fields["length"].(int32)); got != "Пользователь" {
		t.Fatalf("link slice = %q", got)
	}
	if got := sliceByUTF16(doc.Text, quoteEnt.Fields["offset"].(int32), quoteEnt.Fields["length"].(int32)); got != "1. Пользователь — 15 сообщений\n2. Тест 🚀 — 10 сообщений" {
		t.Fatalf("blockquote slice = %q", got)
	}
}

func TestParseWhitespaceTrimExpandableEmojiAndNesting(t *testing.T) {
	cases := []struct {
		name string
		html string
	}{
		{
			name: "leading_and_trailing_newlines",
			html: "\n\n  <b>Привет 👋</b>  \n",
		},
		{
			name: "mid_message_blockquote_trailing_newline",
			html: "<blockquote expandable>\nПервая строка 🔥\nВторая строка 🚀\n</blockquote>\n<i>Подвал</i>",
		},
		{
			name: "tg_emoji_and_link_and_surrogates",
			html: `<tg-emoji emoji-id="5368324170671202286">✨</tg-emoji> <b>👨‍👩‍👧‍👦 <a href="tg://openmessage?user_id=42">Юзер</a></b> 🇷🇺`,
		},
		{
			name: "whitespace_only_entities_dropped",
			html: "<b>   </b><i>\n\t</i>OK",
		},
		{
			name: "code_and_pre_suppress_nested_entities",
			html: `<pre><code class="language-go"><b>x</b> := 1  </code></pre> <code><i>y</i></code>`,
		},
		{
			name: "nested_blockquote_flattened",
			html: "<blockquote>outer <blockquote>inner</blockquote></blockquote>",
		},
		{
			name: "duplicate_same_entity_deduped",
			html: "<b><b>double</b></b>",
		},
		{
			name: "only_whitespace_message",
			html: "<b>  \n\t  </b>",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := Parse(tc.html)
			if err != nil {
				t.Fatalf("Parse(%q) returned error: %v", tc.html, err)
			}
			assertTelegramEntityInvariants(t, doc)
		})
	}
}

func TestParseExpandableBlockquoteCollapsedFlag(t *testing.T) {
	doc, err := Parse("<blockquote expandable>line 1\nline 2\n</blockquote>")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	assertTelegramEntityInvariants(t, doc)
	if len(doc.Entities) != 1 || doc.Entities[0].Name != "messageEntityBlockquote" {
		t.Fatalf("unexpected entities: %+v", doc.Entities)
	}
	if collapsed, _ := doc.Entities[0].Fields["collapsed"].(bool); !collapsed {
		t.Fatalf("expected collapsed=true on expandable blockquote: %+v", doc.Entities[0].Fields)
	}
}

func FuzzParse(f *testing.F) {
	seeds := []string{
		"<b>📊 Статистика админов</b>\n\n<blockquote>1. <a href=\"tg://openmessage?user_id=777000\">Пользователь</a> — 15 сообщений\n2. Тест 🚀 — 10 сообщений\n</blockquote>",
		"<blockquote expandable>\nПривет 🌍\n</blockquote>\n",
		"  <b> <i>тест</i> </b>  ",
		`<tg-emoji emoji-id="12345">🔥</tg-emoji> <a href="https://example.com">link</a>`,
		"<pre><code class=\"language-go\">fmt.Println(\"🚀\")\n</code></pre>",
		"<b></b><i>   </i><u>ok</u>",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, input string) {
		doc, err := Parse(input)
		if err != nil {
			return
		}
		assertTelegramEntityInvariants(t, doc)
	})
}

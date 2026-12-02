package runtime

import "testing"

func TestFormatHTMLAndMarkdown(t *testing.T) {
	html, err := FormatHTML(`<b>A😀</b> <a href="https://example.invalid">B</a>`)
	if err != nil {
		t.Fatal(err)
	}
	if html.Text != "A😀 B" || len(html.Entities) != 2 || html.Entities[0].Type != "bold" || html.Entities[0].Length != 3 || html.Entities[1].Type != "text_link" || html.Entities[1].URL != "https://example.invalid" {
		t.Fatalf("html = %#v", html)
	}
	markdown, err := FormatMarkdown(`**bold** and [link](https://example.invalid)`)
	if err != nil {
		t.Fatal(err)
	}
	if markdown.Text != "bold and link" || len(markdown.Entities) != 2 || markdown.Entities[0].Type != "bold" || markdown.Entities[1].Type != "text_link" {
		t.Fatalf("markdown = %#v", markdown)
	}
	if _, err := FormatMarkdown(`**broken`); err == nil {
		t.Fatal("unclosed markdown accepted")
	}
}

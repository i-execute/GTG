package modules

import (
	"strings"
	"testing"

	"github.com/i-execute/GTG-MTProto-template/internal/rich"
	"github.com/i-execute/GTG-MTProto-template/internal/supervisor"
)

func TestFormatAccountMention(t *testing.T) {
	richU, htmlU := formatAccountMention(supervisor.AccountSnapshot{
		ID:          "acc2",
		SelfID:      100002,
		Username:    "worker_two",
		DisplayName: "Worker Two",
	})
	if richU.Name != "textUrl" || richU.Fields["url"] != "tg://openmessage?user_id=100002" {
		t.Fatalf("unexpected acc2 mention: rich=%+v", richU)
	}
	if !strings.Contains(htmlU, `tg://openmessage?user_id=100002`) || !strings.Contains(htmlU, "Worker Two") {
		t.Fatalf("unexpected acc2 html mention: %q", htmlU)
	}

	richN, htmlN := formatAccountMention(supervisor.AccountSnapshot{
		ID:          "primary",
		SelfID:      100001,
		DisplayName: "Owner Name",
	})
	if richN.Name != "textUrl" || richN.Fields["url"] != "tg://openmessage?user_id=100001" {
		t.Fatalf("unexpected primary mention: rich=%+v", richN)
	}
	if !strings.Contains(htmlN, `tg://openmessage?user_id=100001`) || !strings.Contains(htmlN, "Owner Name") {
		t.Fatalf("unexpected html mention: %q", htmlN)
	}
}

func TestParseUserbotCommandPrefixes(t *testing.T) {
	cases := []struct {
		text, prefix string
		wantCmd      string
		wantArgs     string
	}{
		{".status", ".", "status", ""},
		{".status", "a2", "", ""},
		{".a2 status", "a2", "status", ""},
		{".A2 ai codex hi", "a2", "ai", "codex hi"},
		{".a2status", "a2", "", ""},
		{"a2 status", "a2", "", ""},
		{".! status", "!", "status", ""},
		{".!status", "!", "status", ""},
		{"!status", "!", "status", ""},
		{"/start", ".", "start", ""},
		{"/start", "a2", "", ""},
	}
	for _, tc := range cases {
		cmd, args := parseUserbotCommand(tc.text, tc.prefix)
		if cmd != tc.wantCmd || args != tc.wantArgs {
			t.Errorf("parseUserbotCommand(%q, %q) = (%q, %q), want (%q, %q)",
				tc.text, tc.prefix, cmd, args, tc.wantCmd, tc.wantArgs)
		}
	}
}

func TestStatusBlockquoteCodeHTMLParses(t *testing.T) {
	txt, ents, err := rich.ParseHTML(`<blockquote><code>.prefix [account_id] &lt;new_prefix&gt;</code></blockquote>`)
	if err != nil {
		t.Fatalf("ParseHTML failed: %v", err)
	}
	if txt != ".prefix [account_id] <new_prefix>" || len(ents) < 2 {
		t.Fatalf("unexpected parse result: txt=%q ents=%d", txt, len(ents))
	}
}

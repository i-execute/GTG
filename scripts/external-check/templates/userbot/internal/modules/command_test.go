package modules

import "testing"

func BenchmarkCommand(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		cmd, args := parseUserbotCommand(".status with arguments", ".")
		if cmd == "" || args != "with arguments" {
			b.Fatal(cmd, args)
		}
	}
}

func TestCommandWhitespace(t *testing.T) {
	for _, tc := range []struct{ input, prefix, command, args string }{
		{".status with arguments", ".", "status", "with arguments"},
		{".account\nAI\tтест", "account", "ai", "тест"},
		{".account2 help", "account", "", ""},
		{"/help", ".", "help", ""},
		{"!ai\nnew line", "!", "ai", "new line"},
	} {
		cmd, args := parseUserbotCommand(tc.input, tc.prefix)
		if cmd != tc.command || args != tc.args {
			t.Errorf("%q: got %q %q", tc.input, cmd, args)
		}
	}
}

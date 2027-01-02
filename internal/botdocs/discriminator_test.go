package botdocs

import "testing"

func TestOnlySingleWireValueIsADiscriminator(t *testing.T) {
	cases := []struct{ description, want string }{
		{"For ordered lists, the type of the item label; must be one of “a” for lowercase letters, “A” for uppercase letters, or “1” for decimal numbers", ""},
		{"Optional. The value is always one of x or y.", ""},
		{"Type, must be “left” or “right”", ""},
		{"Type, must be “left”,“right”", ""},
		{"A marker; must be absent when unset", ""},
		{"Type, must be file", "file"},
		{"Type, must be animation. Used on upload.", "animation"},
		{"Status of the user, always “kicked”", "kicked"},
	}
	for _, c := range cases {
		if got := variantFromDescription(c.description); got != c.want {
			t.Errorf("%q: got %q, want %q", c.description, got, c.want)
		}
	}
}

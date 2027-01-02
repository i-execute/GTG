package botdocs

import (
	"errors"
	"testing"
)

func TestRevisionOnlyOrdersComparableDates(t *testing.T) {
	for _, c := range []struct {
		candidate, current string
		older              bool
	}{
		{"December 31, 2025", "January 1, 2026", true},
		{"January 9, 2026", "January 10, 2026", true},
		{"February 29, 2024", "March 1, 2024", true},
		{"January 10, 2026", "January 9, 2026", false},
		{"January 10, 2026", "January 10, 2026", false},
		{"later", "January 9, 2026", false},
		{"January 9, 2026", "later", false},
		{"February 29, 2025", "March 1, 2026", false},
	} {
		e := CheckRevision(c.candidate, c.current)
		if (e != nil) != c.older || (c.older && !errors.Is(e, ErrRejected)) {
			t.Errorf("%+v => %v", c, e)
		}
	}
}

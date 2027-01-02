package sched

import (
	"strconv"
	"testing"
	"time"
)

func TestCalendarWildcardUnion(t *testing.T) {
	for _, expr := range []string{"*,3 6 * * *", "4,* 6 * * *"} {
		c, err := ParseCron(expr)
		if err != nil {
			t.Fatal(err)
		}
		after := time.Date(2026, 1, 1, 6, 0, 0, 0, time.UTC)
		if got := c.Next(after, time.UTC); !got.Equal(after.Add(time.Minute)) {
			t.Errorf("%s: %v", expr, got)
		}
	}
	c, err := ParseCron("0 0 4,* * 1")
	if err != nil {
		t.Fatal(err)
	}
	after := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if got := c.Next(after, time.UTC); got.Day() != 5 {
		t.Fatalf("wildcard union must not make Sunday the fourth eligible: %v", got)
	}
}

func TestCalendarSingleStartStepOne(t *testing.T) {
	c, err := ParseCron("58/1 * * * *")
	if err != nil {
		t.Fatal(err)
	}
	after := time.Date(2026, 1, 1, 6, 58, 0, 0, time.UTC)
	if got := c.Next(after, time.UTC); !got.Equal(after.Add(time.Minute)) {
		t.Fatal(got)
	}
}

func TestCalendarMaximumStep(t *testing.T) {
	max := int(^uint(0) >> 1)
	c, err := ParseCron("1-59/" + strconv.Itoa(max) + " * * * *")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.minute.values) != 1 || !c.minute.match(1) {
		t.Fatalf("invalid step expansion: %d values", len(c.minute.values))
	}
}

func TestCalendarDSTAndCentury(t *testing.T) {
	tests := []struct {
		name, expr, after, want string
		loc                     *time.Location
	}{
		{"fold first", "30 2 * * *", "2026-10-24T23:59:59Z", "2026-10-25T00:30:00Z", Location()},
		{"fold second", "30 2 * * *", "2026-10-25T00:45:00Z", "2026-10-25T01:30:00Z", Location()},
		{"fold strictly later", "30 2 * * *", "2026-10-25T00:30:00Z", "2026-10-25T01:30:00Z", Location()},
		{"gap", "30 2 * * *", "2026-03-28T23:59:59Z", "2026-03-30T00:30:00Z", Location()},
		{"century leap day", "0 0 29 2 *", "2096-03-01T00:00:00Z", "2104-02-29T00:00:00Z", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, err := ParseCron(tc.expr)
			if err != nil {
				t.Fatal(err)
			}
			after, _ := time.Parse(time.RFC3339, tc.after)
			want, _ := time.Parse(time.RFC3339, tc.want)
			if got := c.Next(after, tc.loc); !got.Equal(want) {
				t.Fatalf("got %s; want %s", got.UTC(), want)
			}
		})
	}
	c, err := ParseCron("0 0 31 2 *")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Next(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), nil); !got.IsZero() {
		t.Fatal(got)
	}
}

func TestCalendarAgainstElapsedMinuteOracle(t *testing.T) {
	for _, zone := range []string{"Europe/Amsterdam", "Australia/Lord_Howe", "Asia/Kathmandu", "UTC"} {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			t.Fatal(err)
		}
		for _, epoch := range []time.Time{time.Date(2026, 3, 28, 21, 0, 0, 0, time.UTC), time.Date(2026, 10, 24, 21, 0, 0, 0, time.UTC), time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC), time.Date(2026, 10, 3, 9, 0, 0, 0, time.UTC)} {
			for _, expr := range []string{"*/17 * * * *", "1,28,57 1-4 * * *", "0/23 0,1,18 * * *"} {
				cr, err := ParseCron(expr)
				if err != nil {
					t.Fatal(err)
				}
				for i := 0; i < 48; i++ {
					after := epoch.Add(time.Duration(i)*17*time.Minute + 123*time.Millisecond)
					instant := after.UTC().Truncate(time.Minute).Add(time.Minute)
					end := instant.Add(25 * time.Hour)
					for ; instant.Before(end); instant = instant.Add(time.Minute) {
						wall := instant.In(loc)
						if cr.minute.match(wall.Minute()) && cr.hour.match(wall.Hour()) {
							break
						}
					}
					if !instant.Before(end) {
						t.Fatal("oracle range exhausted")
					}
					if got := cr.Next(after, loc); !got.Equal(instant) {
						t.Fatalf("zone=%s expr=%s after=%s got=%s want=%s", zone, expr, after, got, instant)
					}
				}
			}
		}
	}
}

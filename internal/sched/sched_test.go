package sched

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestParseCron(t *testing.T) {
	valid := []string{"0 0 * * *", "*/15 * * * *", "0 */6 * * *", "30 2 * * 1-5", "0 0 1,15 * *", "15 0-4/2 * * 7"}
	for _, expr := range valid {
		if _, err := ParseCron(expr); err != nil {
			t.Fatalf("ParseCron(%q): %v", expr, err)
		}
	}
	invalid := []string{"", "* * *", "60 * * * *", "* 24 * * *", "x * * * *", "0 0 * * 8", "0 0 0 * *", "*/0 * * * *"}
	for _, expr := range invalid {
		if _, err := ParseCron(expr); err == nil {
			t.Fatalf("ParseCron(%q) accepted", expr)
		}
	}
}

func TestNextDailyAmsterdamAcrossDST(t *testing.T) {
	cron, err := ParseCron("0 0 * * *")
	if err != nil {
		t.Fatal(err)
	}
	loc := Location()
	summer := time.Date(2026, 7, 1, 12, 0, 0, 0, loc)
	next := cron.Next(summer, loc)
	if got := next.Format("2006-01-02 15:04 -0700"); got != "2026-07-02 00:00 +0200" {
		t.Fatalf("summer next = %s", got)
	}
	winter := time.Date(2026, 12, 1, 12, 0, 0, 0, loc)
	next = cron.Next(winter, loc)
	if got := next.Format("2006-01-02 15:04 -0700"); got != "2026-12-02 00:00 +0100" {
		t.Fatalf("winter next = %s", got)
	}
	before := time.Date(2026, 3, 29, 0, 30, 0, 0, loc)
	next = cron.Next(before, loc)
	want := time.Date(2026, 3, 30, 0, 0, 0, 0, loc)
	if !next.Equal(want) {
		t.Fatalf("dst next = %v want %v", next, want)
	}
	if span := next.Sub(before); span != 22*time.Hour+30*time.Minute {
		t.Fatalf("dst day span = %v", span)
	}
}

func TestNextSkipsNonexistentWallTime(t *testing.T) {
	cron, err := ParseCron("30 2 * * *")
	if err != nil {
		t.Fatal(err)
	}
	loc := Location()
	before := time.Date(2026, 3, 28, 12, 0, 0, 0, loc)
	next := cron.Next(before, loc)
	want := time.Date(2026, 3, 30, 2, 30, 0, 0, loc)
	if !next.Equal(want) {
		t.Fatalf("next = %v want %v", next, want)
	}
}

func TestNextHourlyGrid(t *testing.T) {
	cron, err := ParseCron("0 */6 * * *")
	if err != nil {
		t.Fatal(err)
	}
	loc := Location()
	base := time.Date(2026, 6, 1, 5, 59, 0, 0, loc)
	next := cron.Next(base, loc)
	if got := next.Format("15:04"); got != "06:00" {
		t.Fatalf("next = %s", got)
	}
}

func TestStartAutoFiresAndStops(t *testing.T) {
	t.Setenv("GTG_SCHEMA_REFRESH_DISABLE", "")
	t.Setenv("TEST_CRON", "* * * * *")
	var fires atomic.Int64
	base := time.Date(2026, 6, 1, 5, 59, 30, 0, Location())
	now := base
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	startAuto(ctx, "TEST_CRON", func(context.Context) error {
		fires.Add(1)
		return nil
	}, func() time.Time {
		return now
	}, func(d time.Duration, fn func()) {
		now = now.Add(d)
		go fn()
	})
	deadline := time.Now().Add(2 * time.Second)
	for fires.Load() < 3 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if fires.Load() < 3 {
		t.Fatalf("fires = %d", fires.Load())
	}
	cancel()
	before := fires.Load()
	time.Sleep(50 * time.Millisecond)
	if fires.Load() != before {
		t.Fatalf("fired after cancel: %d -> %d", before, fires.Load())
	}
}

func TestStartAutoDisabledAndInvalidCron(t *testing.T) {
	var fires atomic.Int64
	t.Setenv("GTG_SCHEMA_REFRESH_DISABLE", "1")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	now := time.Date(2026, 6, 1, 5, 59, 30, 0, Location())
	instant := func(d time.Duration, fn func()) {
		if ctx.Err() == nil {
			now = now.Add(d)
			go fn()
		}
	}
	startAuto(ctx, "TEST_CRON2", func(context.Context) error { fires.Add(1); return nil }, func() time.Time { return now }, instant)
	time.Sleep(30 * time.Millisecond)
	if fires.Load() != 0 {
		t.Fatal("disabled loop fired")
	}
	t.Setenv("GTG_SCHEMA_REFRESH_DISABLE", "")
	t.Setenv("TEST_CRON2", "not a cron")
	now = time.Date(2026, 6, 1, 23, 59, 30, 0, Location())
	startAuto(ctx, "TEST_CRON2", func(context.Context) error { fires.Add(1); return nil }, func() time.Time { return now }, instant)
	deadline := time.Now().Add(2 * time.Second)
	for fires.Load() < 1 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if fires.Load() < 1 {
		t.Fatal("invalid cron did not fall back to default")
	}
	cancel()
}

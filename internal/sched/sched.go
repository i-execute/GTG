package sched

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"
)

const DefaultCron = "0 0 * * *"

const DefaultLocation = "Europe/Amsterdam"

type field struct {
	all    bool
	values map[int]bool
}

type Cron struct {
	minute field
	hour   field
	dom    field
	month  field
	dow    field
}

func ParseCron(expr string) (*Cron, error) {
	parts := strings.Fields(expr)
	if len(parts) != 5 {
		return nil, fmt.Errorf("sched: cron %q wants 5 fields", expr)
	}
	x := &Cron{}
	fields := []*field{&x.minute, &x.hour, &x.dom, &x.month, &x.dow}
	bounds := [][2]int{{0, 59}, {0, 23}, {1, 31}, {1, 12}, {0, 7}}
	for i, part := range parts {
		if err := fields[i].parse(part, bounds[i][0], bounds[i][1]); err != nil {
			return nil, fmt.Errorf("sched: cron field %d: %w", i+1, err)
		}
	}
	if x.dow.values[7] {
		x.dow.values[0] = true
		delete(x.dow.values, 7)
	}
	return x, nil
}

func (f *field) parse(text string, low, high int) error {
	f.values = map[int]bool{}
	for _, item := range strings.Split(text, ",") {
		if item == "" {
			return fmt.Errorf("empty entry")
		}
		step := 1
		slash := strings.IndexByte(item, '/')
		if slash >= 0 {
			value, err := strconv.Atoi(item[slash+1:])
			if err != nil || value < 1 {
				return fmt.Errorf("bad step in %q", item)
			}
			step = value
			item = item[:slash]
		}
		start, end := low, high
		bareAll := false
		switch {
		case item == "*":
			if step == 1 {
				f.all = true
				bareAll = true
			}
		case strings.Contains(item, "-"):
			bounds := strings.SplitN(item, "-", 2)
			lo, err1 := strconv.Atoi(bounds[0])
			hi, err2 := strconv.Atoi(bounds[1])
			if err1 != nil || err2 != nil || lo < low || hi > high || lo > hi {
				return fmt.Errorf("bad range %q", item)
			}
			start, end = lo, hi
		default:
			value, err := strconv.Atoi(item)
			if err != nil || value < low || value > high {
				return fmt.Errorf("bad value %q", item)
			}
			if slash >= 0 {
				start = value
			} else {
				start, end = value, value
			}
		}
		if bareAll {
			continue
		}
		for value := start; ; value += step {
			f.values[value] = true
			if step > end-value {
				break
			}
		}
	}
	if len(f.values) == 0 && !f.all {
		return fmt.Errorf("no values")
	}
	return nil
}

func (f field) match(value int) bool { return f.all || f.values[value] }

func (f field) restricted() bool { return !f.all }

func (x *Cron) dayMatches(t time.Time) bool {
	if !x.month.match(int(t.Month())) {
		return false
	}
	domOK := x.dom.match(t.Day())
	dowOK := x.dow.match(int(t.Weekday()))
	domRestricted := x.dom.restricted()
	dowRestricted := x.dow.restricted()
	switch {
	case domRestricted && dowRestricted:
		return domOK || dowOK
	case domRestricted:
		return domOK
	case dowRestricted:
		return dowOK
	default:
		return true
	}
}

func (x *Cron) Next(after time.Time, loc *time.Location) time.Time {
	if loc == nil {
		loc = time.UTC
	}
	cursor := after.In(loc)
	cursor = cursor.Add(time.Minute - time.Duration(cursor.Second())*time.Second - time.Duration(cursor.Nanosecond()))
	limit := cursor.AddDate(8, 0, 1)
	for cursor.Before(limit) {
		step := 1
		switch {
		case !x.dayMatches(cursor):
			step = 24*60 - 60*cursor.Hour() - cursor.Minute()
		case !x.hour.match(cursor.Hour()):
			step = 60 - cursor.Minute()
		case x.minute.match(cursor.Minute()):
			return cursor
		}
		next := cursor.Add(time.Duration(step) * time.Minute)
		if _, change := cursor.ZoneBounds(); change.After(cursor) && !change.After(next) {
			next = change
			if seconds := next.Second(); seconds != 0 {
				next = next.Add(time.Duration(60-seconds) * time.Second)
			}
		}
		cursor = next
	}
	return time.Time{}
}

func Location() *time.Location {
	if loc, err := time.LoadLocation(DefaultLocation); err == nil {
		return loc
	}
	return time.UTC
}

type pendingTimer interface {
	Stop() bool
}

func StartAuto(ctx context.Context, cronEnv string, once func(context.Context) error) {
	startAuto(ctx, cronEnv, once, time.Now, func(d time.Duration, fn func()) pendingTimer {
		return time.AfterFunc(d, fn)
	})
}

func startAuto(ctx context.Context, cronEnv string, once func(context.Context) error, now func() time.Time, after func(time.Duration, func()) pendingTimer) {
	if ctx == nil || once == nil || ctx.Err() != nil {
		return
	}
	if os.Getenv("GTG_SCHEMA_REFRESH_DISABLE") == "1" {
		return
	}
	expr := os.Getenv(cronEnv)
	if expr == "" {
		expr = DefaultCron
	}
	cron, err := ParseCron(expr)
	if err != nil {
		log.Printf("gtg: %s=%q invalid (%v), using default %q", cronEnv, expr, err, DefaultCron)
		cron, err = ParseCron(DefaultCron)
		if err != nil {
			return
		}
	}
	loc := Location()
	var lock sync.Mutex
	var pending pendingTimer
	detach := context.AfterFunc(ctx, func() {
		lock.Lock()
		defer lock.Unlock()
		if pending != nil {
			pending.Stop()
			pending = nil
		}
	})
	var arm func()
	arm = func() {
		if ctx.Err() != nil {
			return
		}
		next := cron.Next(now(), loc)
		if next.IsZero() {
			detach()
			return
		}
		delay := next.Sub(now())
		if delay < 0 {
			delay = 0
		}
		lock.Lock()
		defer lock.Unlock()
		if ctx.Err() != nil {
			return
		}
		pending = after(delay, func() {
			if ctx.Err() != nil {
				return
			}
			if err := once(ctx); err != nil && ctx.Err() == nil {
				log.Printf("gtg: scheduled schema refresh failed: %v", err)
			}
			arm()
		})
	}
	arm()
}

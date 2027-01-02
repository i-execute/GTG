package secret

import (
	"sync"
	"testing"
	"time"
)

type observingFixtureClock func() time.Time

func (now observingFixtureClock) Now() time.Time { return now() }
func TestTTLManagerSupportsZeroValue(t *testing.T) {
	var m TTLManager
	defer func() {
		if recover() != nil {
			t.Error("empty manager panicked")
		}
	}()
	if m.Pending() != 0 || len(m.Expire()) != 0 || m.Duration() != 0 {
		t.Fatal("unexpected empty manager")
	}
	m.SetDuration(120)
	m.Track(41)
	m.MarkRead(41)
	if m.Pending() != 1 || len(m.Expire()) != 0 {
		t.Fatal("new entry expired immediately")
	}
	m.Remove(41)
	if m.Pending() != 0 {
		t.Fatal("entry not removed")
	}
}
func TestTTLClockMayObserveManagerDuringNow(t *testing.T) {
	for _, op := range []string{"read", "expire"} {
		t.Run(op, func(t *testing.T) {
			var m *TTLManager
			var observe bool
			now := time.Unix(1000, 0)
			m = NewTTLManager(observingFixtureClock(func() time.Time {
				if observe {
					_ = m.Pending()
				}
				return now
			}))
			m.SetDuration(3)
			m.Track(4)
			if op == "expire" {
				m.MarkRead(4)
				now = now.Add(4 * time.Second)
			}
			observe = true
			done := make(chan bool, 1)
			go func() {
				if op == "read" {
					m.MarkRead(4)
					done <- m.Pending() == 1
				} else {
					out := m.Expire()
					done <- len(out) == 1 && out[0] == 4
				}
			}()
			select {
			case ok := <-done:
				if !ok {
					t.Fatal("wrong TTL outcome")
				}
			case <-time.After(1 * time.Second):
				t.Fatal("clock callback locked out of Pending")
			}
		})
	}
}

func TestTTLSerializesCallerClock(t *testing.T) {
	count := 0
	m := NewTTLManager(observingFixtureClock(func() time.Time { count++; return time.Unix(int64(count), 0) }))
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 16 {
				m.MarkRead(1)
				m.Expire()
			}
		}()
	}
	wg.Wait()
	if count != 8*16*2 {
		t.Fatalf("clock call count: %d", count)
	}
}

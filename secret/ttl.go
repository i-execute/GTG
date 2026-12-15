package secret

import (
	"sync"
	"time"
)

type Clock interface {
	Now() time.Time
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

type TTLManager struct {
	mu      sync.Mutex
	clock   Clock
	ttl     time.Duration
	entries map[int64]time.Time
}

func NewTTLManager(clock Clock) *TTLManager {
	if clock == nil {
		clock = realClock{}
	}
	return &TTLManager{clock: clock, entries: make(map[int64]time.Time)}
}

func (x *TTLManager) SetDuration(seconds int32) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.ttl = time.Duration(seconds) * time.Second
}

func (x *TTLManager) Duration() time.Duration {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.ttl
}

func (x *TTLManager) Track(randomID int64) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.entries[randomID] = time.Time{}
}

func (x *TTLManager) MarkRead(randomIDs ...int64) {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.ttl <= 0 {
		return
	}
	expiry := x.clock.Now().Add(x.ttl)
	for _, randomID := range randomIDs {
		x.entries[randomID] = expiry
	}
}

func (x *TTLManager) Remove(randomIDs ...int64) {
	x.mu.Lock()
	defer x.mu.Unlock()
	for _, randomID := range randomIDs {
		delete(x.entries, randomID)
	}
}

func (x *TTLManager) Flush() []int64 {
	x.mu.Lock()
	defer x.mu.Unlock()
	out := make([]int64, 0, len(x.entries))
	for randomID := range x.entries {
		out = append(out, randomID)
	}
	x.entries = make(map[int64]time.Time)
	return out
}

func (x *TTLManager) Expire() []int64 {
	x.mu.Lock()
	defer x.mu.Unlock()
	now := x.clock.Now()
	var out []int64
	for randomID, expiry := range x.entries {
		if !expiry.IsZero() && !expiry.After(now) {
			out = append(out, randomID)
			delete(x.entries, randomID)
		}
	}
	return out
}

func (x *TTLManager) Pending() int {
	x.mu.Lock()
	defer x.mu.Unlock()
	return len(x.entries)
}

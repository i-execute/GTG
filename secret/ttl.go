package secret

import (
	"sync"
	"time"
)

type Clock interface {
	Now() time.Time
}

type ttlEntry struct {
	duration time.Duration
	expires  time.Time
}

type TTLManager struct {
	mu      sync.Mutex
	clockMu sync.Mutex
	clock   Clock
	ttl     time.Duration
	entries map[int64]ttlEntry
}

func NewTTLManager(clock Clock) *TTLManager {
	return &TTLManager{clock: clock}
}

func (x *TTLManager) now() time.Time {
	if x.clock == nil {
		return time.Now()
	}
	x.clockMu.Lock()
	defer x.clockMu.Unlock()
	return x.clock.Now()
}

func (x *TTLManager) SetDuration(seconds int32) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.ttl = time.Duration(max(seconds, 0)) * time.Second
}

func (x *TTLManager) Duration() time.Duration {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.ttl
}

func (x *TTLManager) Track(randomID int64) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.trackLocked(randomID, x.ttl)
}

func (x *TTLManager) trackFor(randomID int64, seconds int32) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.trackLocked(randomID, time.Duration(seconds)*time.Second)
}

func (x *TTLManager) trackLocked(randomID int64, duration time.Duration) {
	if duration <= 0 {
		return
	}
	if x.entries == nil {
		x.entries = make(map[int64]ttlEntry)
	}
	if _, exists := x.entries[randomID]; !exists {
		x.entries[randomID] = ttlEntry{duration: duration}
	}
}

func (x *TTLManager) MarkRead(randomIDs ...int64) {
	now := x.now()
	x.mu.Lock()
	defer x.mu.Unlock()
	for _, id := range randomIDs {
		entry, ok := x.entries[id]
		if !ok || !entry.expires.IsZero() {
			continue
		}
		entry.expires = now.Add(entry.duration)
		x.entries[id] = entry
	}
}

func (x *TTLManager) forgetUnread(id int64) {
	x.mu.Lock()
	defer x.mu.Unlock()
	if entry, ok := x.entries[id]; ok && entry.expires.IsZero() {
		delete(x.entries, id)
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
	x.entries = make(map[int64]ttlEntry)
	return out
}

func (x *TTLManager) Expire() []int64 {
	now := x.now()
	x.mu.Lock()
	defer x.mu.Unlock()
	var out []int64
	for randomID, entry := range x.entries {
		if !entry.expires.IsZero() && !entry.expires.After(now) {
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

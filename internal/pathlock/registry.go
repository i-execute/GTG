package pathlock

import (
	"path/filepath"
	"sync"
)

type entry struct {
	mu    sync.Mutex
	users int
}

type Registry struct {
	mu      sync.Mutex
	entries map[string]*entry
}

func (r *Registry) Acquire(path string) func() {
	key := filepath.Clean(path)
	if abs, err := filepath.Abs(key); err == nil {
		key = abs
	}
	r.mu.Lock()
	if r.entries == nil {
		r.entries = make(map[string]*entry)
	}
	e := r.entries[key]
	if e == nil {
		e = &entry{}
		r.entries[key] = e
	}
	e.users++
	r.mu.Unlock()
	e.mu.Lock()
	return func() {
		e.mu.Unlock()
		r.mu.Lock()
		e.users--
		if e.users == 0 {
			delete(r.entries, key)
		}
		r.mu.Unlock()
	}
}

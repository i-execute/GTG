package session

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"
)

func TestStorePathLockSerializesConcurrentUpdates(t *testing.T) {
	dir := t.TempDir()
	const workers = 6
	const files = 4
	const steps = 10
	var counters [files]int
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range steps {
				for i := range counters {
					path := filepath.Join(dir, fmt.Sprint(i))
					err := withStoreLock(path, func() error { counters[i]++; return nil })
					if err != nil {
						t.Error(err)
						return
					}
				}
			}
		}()
	}
	wg.Wait()
	for i, n := range counters {
		if n != workers*steps {
			t.Fatalf("file %d: %d writes", i, n)
		}
	}
}

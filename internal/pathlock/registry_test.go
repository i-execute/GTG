package pathlock

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"
)

func TestCompletedPathsRetired(t *testing.T) {
	var r Registry
	dir := t.TempDir()
	const paths = 256
	release := make([]func(), 0, paths)
	for i := range paths {
		release = append(release, r.Acquire(filepath.Join(dir, fmt.Sprint(i))))
	}
	if len(r.entries) != paths {
		t.Fatal("missing active entries")
	}
	for _, done := range release {
		done()
	}
	if len(r.entries) != 0 {
		t.Fatalf("registry still retains inactive paths: %d", len(r.entries))
	}
}
func TestAliasedPathsSerializeAndRetire(t *testing.T) {
	var r Registry
	dir := t.TempDir()
	var wg sync.WaitGroup
	n := 0
	for i := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 64 {
				path := filepath.Join(dir, "fixture")
				if i%2 != 0 {
					path = dir + string(filepath.Separator) + "." + string(filepath.Separator) + "fixture"
				}
				done := r.Acquire(path)
				n++
				done()
			}
		}()
	}
	wg.Wait()
	if n != 16*64 || len(r.entries) != 0 {
		t.Fatalf("count=%d, retained=%d", n, len(r.entries))
	}
}

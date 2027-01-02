package turbo

import (
	"fmt"
	"sync/atomic"
	"testing"
	"time"
)

func TestSlowProgressDoesNotHoldPartScheduler(t *testing.T) {
	q := newPartQueue(3, 3072)
	if p := q.claim(); p != 0 {
		t.Fatal(p)
	}
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() { q.complete(1024, func(n, total int64) { close(entered); <-release }); close(done) }()
	<-entered
	defer func() { close(release); <-done }()
	next := make(chan int32, 1)
	go func() { next <- q.claim() }()
	select {
	case n := <-next:
		if n != 1 {
			t.Fatal(n)
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("callback held scheduler lock")
	}
}

var retainedScheduler atomic.Pointer[partQueue]

func BenchmarkNewPartScheduler(b *testing.B) {
	for _, parts := range []int32{4000, 8000, 1 << 20} {
		b.Run(fmt.Sprint(parts), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				q := newPartQueue(parts, int64(parts)*1024)
				retainedScheduler.Store(q)
			}
		})
	}
}

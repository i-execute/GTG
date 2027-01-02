package runtime

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
)

func TestRouterStatefulMiddlewareKeepsPerRouteState(t *testing.T) {
	r := NewRouter()
	var builds int
	var seen []int
	if e := r.Use(func(next Handler) Handler {
		builds++
		n := 0
		return func(c context.Context, u Update) error { n++; seen = append(seen, n); return next(c, u) }
	}); e != nil {
		t.Fatal(e)
	}
	r.Handle(0, 0, func(context.Context, Update) error { return nil })
	for i := 0; i < 3; i++ {
		if e := r.Dispatch(context.Background(), Update{}); e != nil {
			t.Fatal(e)
		}
	}
	if builds != 1 || !reflect.DeepEqual(seen, []int{1, 2, 3}) {
		t.Fatalf("constructed=%d per-route sequence=%v", builds, seen)
	}
}
func TestRouterConcurrentFirstDispatchAndMiddlewareGeneration(t *testing.T) {
	r := NewRouter()
	var builds, calls atomic.Int64
	r.Use(func(next Handler) Handler { builds.Add(1); return next })
	r.Handle(0, 0, func(context.Context, Update) error { calls.Add(1); return nil })
	var wg sync.WaitGroup
	for i := 0; i < 48; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if e := r.Dispatch(context.Background(), Update{}); e != nil {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	if builds.Load() != 1 || calls.Load() != 48 {
		t.Fatal(builds.Load(), calls.Load())
	}
	failure := errors.New("added middleware")
	r.Use(func(Handler) Handler { return func(context.Context, Update) error { return failure } })
	if e := r.Dispatch(context.Background(), Update{}); !errors.Is(e, failure) || calls.Load() != 48 {
		t.Fatal(e, calls.Load())
	}
}
func BenchmarkStatefulRouteDispatch(b *testing.B) {
	r := NewRouter()
	for i := 0; i < 3; i++ {
		r.Use(func(next Handler) Handler {
			var n int
			return func(c context.Context, u Update) error {
				n++
				if n < 0 {
					b.Fatal(n)
				}
				return next(c, u)
			}
		})
	}
	r.Handle(0, 0, func(context.Context, Update) error { return nil })
	ctx := context.Background()
	r.Dispatch(ctx, Update{})
	b.ReportAllocs()
	for b.Loop() {
		if e := r.Dispatch(ctx, Update{}); e != nil {
			b.Fatal(e)
		}
	}
}

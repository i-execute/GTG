package auth

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/i-execute/GTG/tl"
)

type callbackCaller func(context.Context, tl.Dynamic) (tl.Dynamic, error)

func (f callbackCaller) Call(ctx context.Context, r tl.Dynamic) (tl.Dynamic, error) { return f(ctx, r) }

func TestFlowConcurrentCloseAndCalls(t *testing.T) {
	ctx := context.Background()
	for range 24 {
		var n atomic.Int32
		f, err := NewFlow(callbackCaller(func(_ context.Context, r tl.Dynamic) (tl.Dynamic, error) {
			if got, exists := r.Fields["api_hash"]; exists && got != "fixture-api-hash" {
				t.Errorf("wrong in-flight hash")
			}
			n.Add(1)
			return tl.Dynamic{Name: "boolTrue"}, nil
		}), 761, []byte("fixture-api-hash"))
		if err != nil {
			t.Fatal(err)
		}
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := range 5 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				var err error
				switch i {
				case 0:
					_, err = f.SendCode(ctx, "+10000000")
				case 1:
					_, err = f.ExportLoginToken(ctx, []int64{12})
				case 2:
					_, err = f.LogOut(ctx)
				case 3:
					_, err = f.ImportLoginToken(ctx, []byte("token"))
				case 4:
					f.Close()
				}
				if err != nil && !errors.Is(err, ErrFlow) {
					t.Errorf("unexpected result: %v", err)
				}
			}()
		}
		close(start)
		wg.Wait()
		before := n.Load()
		if _, err := f.LogOut(ctx); !errors.Is(err, ErrFlow) || n.Load() != before {
			t.Fatal("closed flow issued RPC")
		}
	}
}
func TestFlowAllowsCallerToCloseIt(t *testing.T) {
	var f *Flow
	var err error
	f, err = NewFlow(callbackCaller(func(_ context.Context, req tl.Dynamic) (tl.Dynamic, error) {
		f.Close()
		return tl.Dynamic{Name: "boolTrue"}, nil
	}), 7, []byte("fixture"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.SendCode(context.Background(), "123"); err != nil {
		t.Fatal(err)
	}
	if _, err = f.SendCode(context.Background(), "123"); !errors.Is(err, ErrFlow) {
		t.Fatal(err)
	}
}

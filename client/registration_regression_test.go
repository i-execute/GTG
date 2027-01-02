package client

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/i-execute/GTG/tlpack"
)

func TestManagedOnUpdateDuringConnectionPublication(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		native := new(Client)
		native.mu.Lock()
		x, err := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) { return native, nil }, nil, RetryPolicy{})
		if err != nil {
			t.Fatal(err)
		}
		defer x.Close()
		var oldCalls, newCalls atomic.Int32
		x.OnUpdate(func(*tlpack.Object) { oldCalls.Add(1) })
		done := make(chan error, 1)
		go func() { done <- x.Connect(context.Background()) }()
		synctest.Wait()
		x.OnUpdate(func(*tlpack.Object) { newCalls.Add(1) })
		native.mu.Unlock()
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		native.deliverPushedObjects([]*tlpack.Object{new(tlpack.Object)})
		if oldCalls.Load() != 0 || newCalls.Load() != 1 {
			t.Fatalf("stale registration: old=%d new=%d", oldCalls.Load(), newCalls.Load())
		}
	})
}

package runtime_test

import (
	"sync"
	"testing"

	"github.com/i-execute/GTG/runtime"
	"github.com/i-execute/GTG/updates"
)

func requireComparable[T comparable]() {}

func TestPublicStateTypesRemainComparable(t *testing.T) {
	requireComparable[updates.State]()
	requireComparable[runtime.MTProtoAdapter]()
	var a, b updates.State
	var wg sync.WaitGroup
	for i := 1; i <= 32; i++ {
		wg.Add(1)
		go func(id int64) {
			defer wg.Done()
			if err := a.SetChannelPTS(id, int(id)); err != nil {
				t.Error(err)
			}
			if n, ok := a.ChannelPTS(id); !ok || n != int(id) {
				t.Errorf("wrong channel %d: %d %v", id, n, ok)
			}
			if _, ok := b.ChannelPTS(id); ok {
				t.Errorf("shared zero-value state for %d", id)
			}
		}(int64(i))
	}
	wg.Wait()
}

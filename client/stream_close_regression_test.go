package client

import (
	"context"
	"sync"
	"testing"

	"github.com/i-execute/GTG/internal/bootstrap"
)

func TestCloseWithConcurrentUpdateReaders(t *testing.T) {
	x := &Client{session: new(bootstrap.EncryptedSession), stream: new(bootstrap.Stream)}
	x.lifetime, x.shutdown = context.WithCancel(context.Background())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	begin := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			<-begin
			for j := 0; j < 50; j++ {
				if n%2 == 0 {
					_, _ = x.NextUpdate(ctx)
				} else {
					_ = x.PollPush(ctx)
				}
			}
		}(i)
	}
	close(begin)
	if err := x.Close(); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
}

package client

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/i-execute/GTG/internal/bootstrap"
)

func TestCloseWithCanceledLoginRequests(t *testing.T) {
	x := &Client{session: new(bootstrap.EncryptedSession), apiID: 7, apiHash: []byte("synthetic")}
	x.lifetime, x.shutdown = context.WithCancel(context.Background())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	begin := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			<-begin
			for j := 0; j < 20; j++ {
				var err error
				if n%2 == 0 {
					_, _, err = x.SendCode(ctx, "test")
				} else {
					_, err = x.ExportLoginToken(ctx)
				}
				if !errors.Is(err, context.Canceled) {
					t.Errorf("canceled login: %v", err)
					return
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

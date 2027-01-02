package client

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

func TestManagedSynchronousPushCallbackCanInvokeRPC(t *testing.T) {
	var server *bootstrap.FakeServer
	var armed atomic.Bool
	server, x := startFakeManaged(t, func(req tl.Dynamic) ([]byte, error) {
		if req.Name == "help.getConfig" && armed.Swap(false) {
			update, err := bootstrap.FakeUpdateNewMessage(101, 1, "managed")
			if err != nil {
				return nil, err
			}
			if err = server.Push(update); err != nil {
				return nil, err
			}
		}
		return bootstrap.FakeDefaultResult(req.Name)
	}, nil)
	ctx, stop := context.WithTimeout(context.Background(), 4*time.Second)
	defer stop()
	if _, err := x.InvokeObject(ctx, "help.getNearestDc", nil); err != nil {
		t.Fatal(err)
	}
	var callbacks int
	var nestedErr error
	x.OnUpdate(func(*tlpack.Object) {
		callbacks++
		ctx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
		defer cancel()
		_, nestedErr = x.InvokeObject(ctx, "help.getNearestDc", nil)
	})
	armed.Store(true)
	if _, err := x.GetConfig(ctx); err != nil {
		t.Fatal(err)
	}
	if callbacks != 1 || nestedErr != nil {
		t.Fatalf("callbacks=%d nested RPC err=%v", callbacks, nestedErr)
	}
}

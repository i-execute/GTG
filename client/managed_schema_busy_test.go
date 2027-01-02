package client

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func TestManagedRefreshDoesNotWaitBehindRestoreOrRPC(t *testing.T) {
	for _, phase := range []string{"restore", "rpc"} {
		t.Run(phase, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			entered := make(chan struct{})
			session := &objectSessionFake{}
			session.call = func(ctx context.Context, _ tl.Dynamic) (tl.Dynamic, error) {
				close(entered)
				<-ctx.Done()
				return tl.Dynamic{}, ctx.Err()
			}
			x, err := NewManaged(managedConfig(), func(ctx context.Context, _ Config) (RPCSession, error) {
				if phase == "restore" {
					close(entered)
					<-ctx.Done()
					return nil, ctx.Err()
				}
				return session, nil
			}, nil, RetryPolicy{})
			if err != nil {
				t.Fatal(err)
			}
			defer x.Close()
			if err := x.SetSchema(schema.Builtin(), 237); err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() { _, err := x.Call(ctx, tl.Dynamic{Name: "help.getConfig"}); done <- err }()
			select {
			case <-entered:
			case <-time.After(time.Second):
				cancel()
				<-done
				t.Fatal("operation did not start")
			}
			refresh := make(chan error, 1)
			go func() { refresh <- x.SetSchema(schema.Builtin(), 238) }()
			select {
			case err := <-refresh:
				if !errors.Is(err, ErrSchemaBusy) {
					cancel()
					<-done
					t.Fatal("busy schema refresh was not rejected", err)
				}
			case <-time.After(time.Second):
				cancel()
				<-done
				<-refresh
				t.Fatal("schema refresh waited behind an operation and can invert loader locks")
			}
			cancel()
			<-done
			if x.ActiveLayer() != 237 {
				t.Fatal("busy refresh changed the accepted layer")
			}
		})
	}
}

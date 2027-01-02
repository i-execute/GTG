package client

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

func TestInitializationPushReachesCallbacksAfterUnlock(t *testing.T) {
	for _, kind := range []string{"native", "managed", "bot"} {
		for _, initFail := range []bool{false, true} {
			mode := kind
			if initFail {
				mode += "_init_error"
			}
			t.Run(mode, func(t *testing.T) {
				ctx, stop := context.WithTimeout(t.Context(), 4*time.Second)
				defer stop()
				var srv *bootstrap.FakeServer
				var armed atomic.Bool
				var business atomic.Int32
				handler := func(q tl.Dynamic) ([]byte, error) {
					push := func(id int32) error {
						u, e := bootstrap.FakeUpdateNewMessage(id, 92, "local")
						if e != nil {
							return e
						}
						return srv.Push(u)
					}
					if q.Name == "help.getConfig" && armed.Swap(false) {
						if e := push(1); e != nil {
							return nil, e
						}
						if initFail {
							return refFixtureError(403, "TEST_INIT_REJECTED")
						}
					}
					if q.Name == "help.getNearestDc" || q.Name == "auth.importBotAuthorization" {
						business.Add(1)
						if e := push(2); e != nil {
							return nil, e
						}
						if q.Name == "auth.importBotAuthorization" {
							return refFixtureError(401, "TEST_TOKEN_REJECTED")
						}
					}
					return bootstrap.FakeDefaultResult(q.Name)
				}
				var run func() error
				var ping func(context.Context, uint64) error
				var listen func(func(*tlpack.Object))
				if kind == "managed" {
					var m *Managed
					srv, m = startFakeManaged(t, handler, nil)
					listen = m.OnUpdate
					ping = m.Ping
					run = func() error { _, e := m.InvokeAny(ctx, "help.getNearestDc", nil); return e }
				} else {
					var x *Client
					srv, x, _ = startFakeClient(t, handler)
					listen = x.OnUpdate
					ping = x.PingContext
					if kind == "bot" {
						run = func() error { _, e := x.AuthorizeBot(ctx, []byte("synthetic")); return e }
					} else {
						run = func() error { _, e := x.InvokeAny(ctx, "help.getNearestDc", nil); return e }
					}
				}
				var got []int32
				listen(func(o *tlpack.Object) {
					f, ok := o.At("message.id")
					id, num := f.Int32()
					if !ok || !num {
						t.Error("wrong update")
						return
					}
					got = append(got, id)
					pctx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
					defer cancel()
					if e := ping(pctx, uint64(600+id)); e != nil {
						t.Errorf("reentrant ping: %v", e)
					}
				})
				armed.Store(true)
				e := run()
				var rpc *RPCError
				expected := []int32{1, 2}
				if initFail {
					expected = expected[:1]
					if !errors.As(e, &rpc) || rpc.Message != "TEST_INIT_REJECTED" || business.Load() != 0 {
						t.Fatal("init result", business.Load(), e)
					}
				} else if kind == "bot" {
					if !errors.As(e, &rpc) || rpc.Message != "TEST_TOKEN_REJECTED" {
						t.Fatal(e)
					}
				} else if e != nil {
					t.Fatal(e)
				}
				if !slices.Equal(got, expected) {
					t.Fatalf("updates=%v expected=%v", got, expected)
				}
			})
		}
	}
}

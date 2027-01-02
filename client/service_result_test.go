package client

import (
	"context"
	"testing"
	"time"

	"github.com/i-execute/GTG/tlpack"
)

func TestRawStandaloneServiceResults(t *testing.T) {
	for _, continuous := range []bool{false, true} {
		t.Run(map[bool]string{false: "sync", true: "continuous"}[continuous], func(t *testing.T) {
			_, x, cfg := startFakeClient(t, nil)
			if continuous {
				_ = x.Close()
				cfg.UpdateBuffer = 8
				var err error
				x, err = Dial(context.Background(), cfg)
				if err != nil {
					t.Fatal(err)
				}
				defer x.Close()
			}
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			result, err := x.InvokeObject(ctx, "ping", map[string]tlpack.Value{"ping_id": tlpack.VInt64(9007199254740993)})
			if err != nil {
				t.Fatal("raw standalone ping", err)
			}
			pingID, _ := result.At("ping_id")
			if id, _ := pingID.Int64(); id != 9007199254740993 {
				t.Fatal("pong precision", id)
			}
			result, err = x.InvokeObject(ctx, "get_future_salts", map[string]tlpack.Value{"num": tlpack.VInt32(2)})
			if err != nil {
				t.Fatal("standalone future salts", err)
			}
			salts, _ := result.At("salts")
			if list, _ := salts.List(); len(list) != 2 {
				t.Fatal("future salt result")
			}
			if len(x.session.FutureSalts()) != 2 {
				t.Fatal("service state not adopted")
			}
			legacy, err := x.Invoke(ctx, "get_future_salts", Params{"num": int32(1)})
			if err != nil || legacy.Name() != "future_salts" {
				t.Fatal("legacy standalone result", err)
			}
			anyRes, err := x.InvokeAny(ctx, "get_future_salts", Params{"num": int32(1)})
			if err != nil || anyRes.Object().Plan().Name != "future_salts" {
				t.Fatal("InvokeAny standalone result", err)
			}
			if continuous {
				idle, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
				defer cancel()
				if _, err := x.NextUpdate(idle); err == nil {
					t.Fatal("service reply leaked into update queue")
				}
			}
		})
	}
}

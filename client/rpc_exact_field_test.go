package client

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func TestBoundRPCNeverDropsUnrecognizedFields(t *testing.T) {
	for _, mode := range []string{"native", "managed"} {
		t.Run(mode, func(t *testing.T) {
			var count atomic.Int32
			check := func(q tl.Dynamic) ([]byte, error) {
				if q.Name == "messages.sendMedia" {
					count.Add(1)
					return schema.Builtin().Encode(tl.Dynamic{Name: "updatesTooLong"})
				}
				return bootstrap.FakeDefaultResult(q.Name)
			}
			var c interface {
				BindSchema() (*tl.Schema, func(context.Context, tl.Dynamic) (tl.Dynamic, error))
				Call(context.Context, tl.Dynamic) (tl.Dynamic, error)
			}
			if mode == "native" {
				_, v, _ := startFakeClient(t, check)
				c = v
			} else {
				_, v := startFakeManaged(t, check, nil)
				c = v
			}
			_, bound := c.BindSchema()
			var q tl.Dynamic
			for _, at := range []string{"envelope", "nested", "reserved"} {
				m := tl.Dynamic{Name: "inputMediaDice", Fields: map[string]any{"emoticon": "🎲"}}
				q = tl.Dynamic{Name: "messages.sendMedia", Fields: map[string]any{"peer": tl.Dynamic{Name: "inputPeerSelf"}, "media": m, "message": "", "random_id": int64(77)}}
				switch at {
				case "envelope":
					q.Fields["future_delivery_scope"] = "private"
				case "nested":
					m.Fields["future_timer"] = int32(8)
				case "reserved":
					q.Fields["flags"] = int32(1 << 30)
				}
				if _, e := bound(t.Context(), q); !errors.Is(e, ErrParam) || count.Load() != 0 {
					t.Fatalf("%s silently changed on %s: err=%v sent=%d", at, mode, e, count.Load())
				}
			}
			delete(q.Fields, "flags")
			q.Fields["local_metadata"] = "not part of TL"
			if _, e := c.Call(t.Context(), q); e != nil || count.Load() != 1 {
				t.Fatal("compatibility of legacy calls changed", mode, e, count.Load())
			}
		})
	}
}

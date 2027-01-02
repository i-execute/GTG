package client

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/runtime"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/updates"
)

func TestNativeAndManagedLayerRefreshDuringSynchronousDifferenceDelivery(t *testing.T) {
	before := schema.Builtin()
	ds := before.Declarations()
	for i := range ds {
		if ds[i].Name == "message" {
			ds[i].Constructor = 0x9938ee01
		}
	}
	after, e := tl.Build(ds)
	if e != nil {
		t.Fatal(e)
	}
	payload := fakeDifferencePayload(t, true)
	response, _, e := before.Decode(payload)
	if e != nil {
		t.Fatal(e)
	}
	original := response.Fields["other_updates"].([]any)[0].(tl.Dynamic).Fields["message"].(tl.Dynamic)
	wire, e := before.EncodeStrict(original)
	if e != nil {
		t.Fatal(e)
	}
	for _, kind := range []string{"native", "managed"} {
		t.Run(kind, func(t *testing.T) {
			var server *bootstrap.FakeServer
			var c interface {
				updates.Caller
				SetSchema(*tl.Schema, int) error
				ActiveSchema() *tl.Schema
				OnUpdate(func(*tlpack.Object))
			}
			handler := func(req tl.Dynamic) ([]byte, error) {
				if req.Name == "updates.getDifference" {
					if e := server.Push(callbackUpdate()); e != nil {
						return nil, e
					}
					return bytes.Clone(payload), nil
				}
				return bootstrap.FakeDefaultResult(req.Name)
			}
			if kind == "managed" {
				server, c = startFakeManaged(t, handler, nil)
			} else {
				server, c, _ = startFakeClient(t, handler)
			}
			var switched bool
			c.OnUpdate(func(*tlpack.Object) {
				if e := c.SetSchema(after, schema.BuiltinLayer()+1); e != nil {
					t.Error(e)
					return
				}
				switched = true
			})
			state, _ := updates.New(updates.Snapshot{PTS: 1, Date: 1})
			a, e := runtime.NewMTProtoAdapter(c, state, entities.New(), 100*time.Millisecond)
			if e != nil {
				t.Fatal(e)
			}
			ctx, stop := context.WithTimeout(t.Context(), 2*time.Second)
			defer stop()
			done := errors.New("source packet delivered")
			e = a.Run(ctx, func(ctx context.Context, u runtime.Update) error {
				m := u.PrimaryMessage()
				s, ok := updates.DecodingSchema(ctx)
				if m == nil || !switched || c.ActiveSchema() != after || !ok || s != before {
					t.Fatalf("switch=%t decode/current/source provenance mismatch: %v", switched, ok)
				}
				if !bytes.Equal(m.Raw, wire) {
					t.Fatalf("source wire lost: %x / %x", m.Raw[:min(4, len(m.Raw))], wire[:4])
				}
				return done
			})
			if !errors.Is(e, done) {
				t.Fatal(e)
			}
		})
	}
}

func TestNativeSourcedPushReadsFromActualQueue(t *testing.T) {
	server, c := streamingClient(t, 4)
	if e := server.Push(callbackUpdate()); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	v, s, e := c.NextDynamicUpdateWithSchema(ctx)
	if e != nil || s != schema.Builtin() || v.Fields["query_id"] != int64(9007199254740993) {
		t.Fatal(v.Name, e)
	}
}

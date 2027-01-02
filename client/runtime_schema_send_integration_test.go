package client

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/runtime"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/updates"
)

func TestRuntimeCopiesThroughBothNativeClientPaths(t *testing.T) {
	for _, mode := range []string{"native", "managed"} {
		t.Run(mode, func(t *testing.T) {
			var count atomic.Int32
			check := func(q tl.Dynamic) ([]byte, error) {
				if q.Name == "messages.sendMedia" || q.Name == "messages.sendMultiMedia" {
					count.Add(1)
					if q.Fields["peer"].(tl.Dynamic).Fields["channel_id"] != int64(44) || q.Fields["invert_media"] != true {
						t.Errorf("%s wrong envelope: %v", mode, q)
					}
					media := q.Fields["media"]
					if items, ok := q.Fields["multi_media"].([]any); ok {
						if len(items) != 2 {
							t.Error(items)
						}
						media = items[1].(tl.Dynamic).Fields["media"]
					}
					if media.(tl.Dynamic).Fields["ttl_seconds"] != int32(27) {
						t.Errorf("dropped timer: %v", q)
					}
					return schema.Builtin().Encode(tl.Dynamic{Name: "updatesTooLong"})
				}
				return bootstrap.FakeDefaultResult(q.Name)
			}
			var c interface {
				Call(context.Context, tl.Dynamic) (tl.Dynamic, error)
			}
			if mode == "native" {
				_, v, _ := startFakeClient(t, check)
				c = v
			} else {
				_, v := startFakeManaged(t, check, nil)
				c = v
			}
			peers := entities.New()
			if e := peers.Put(entities.Entity{Kind: entities.Channel, ID: 44, AccessHash: 77}); e != nil {
				t.Fatal(e)
			}
			st, e := updates.New(updates.Snapshot{})
			if e != nil {
				t.Fatal(e)
			}
			adapter, e := runtime.NewMTProtoAdapter(c, st, peers, 100*time.Millisecond)
			if e != nil {
				t.Fatal(e)
			}
			msg := runtime.Message{Kind: runtime.KindPhoto, CaptionAboveMedia: true, Media: &runtime.Media{Photo: &runtime.PhotoMedia{ID: 91, AccessHash: 45, FileReference: []byte{1}}, Source: tl.Dynamic{Name: "messageMediaPhoto", Fields: map[string]any{"ttl_seconds": int32(27)}}}}
			reply, e := adapter.CopyMedia(t.Context(), -1000000000044, &msg, 19)
			if e != nil || reply.Name != "updatesTooLong" {
				t.Fatal(e, reply)
			}
			reply, e = adapter.CopyAlbum(t.Context(), -1000000000044, []runtime.Message{msg, msg}, []int64{7, 9})
			if e != nil || reply.Name != "updatesTooLong" || count.Load() != 2 {
				t.Fatal(e, reply, count.Load())
			}
		})
	}
}

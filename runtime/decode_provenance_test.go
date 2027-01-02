package runtime

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/updates"
)

type switchAfterDecode struct {
	next    func(context.Context) (tl.Dynamic, *tl.Schema, error)
	rpc     func(context.Context, tl.Dynamic) (tl.Dynamic, *tl.Schema, error)
	current *tl.Schema
	stream  bool
}

func (s *switchAfterDecode) ActiveSchema() *tl.Schema { return s.current }
func (s *switchAfterDecode) Call(ctx context.Context, d tl.Dynamic) (tl.Dynamic, error) {
	v, _, e := s.rpc(ctx, d)
	return v, e
}
func (s *switchAfterDecode) CallWithDecodeSchema(ctx context.Context, d tl.Dynamic) (tl.Dynamic, *tl.Schema, error) {
	return s.rpc(ctx, d)
}
func (s *switchAfterDecode) UpdateStreamEnabled() bool { return s.stream }
func (s *switchAfterDecode) NextDynamicUpdate(ctx context.Context) (tl.Dynamic, error) {
	v, _, e := s.next(ctx)
	return v, e
}
func (s *switchAfterDecode) NextDynamicUpdateWithSchema(ctx context.Context) (tl.Dynamic, *tl.Schema, error) {
	return s.next(ctx)
}

func TestUpdateRawUsesSourcePacketLayerRatherThanNewerCurrentLayer(t *testing.T) {
	old, latest := schema.Builtin(), futureMessageSchema(t)
	for _, kind := range []string{"difference", "push", "channel"} {
		t.Run(kind, func(t *testing.T) {
			peer := retainedValue(t, "peerUser", map[string]any{"user_id": int64(42)})
			if kind == "channel" {
				peer = retainedValue(t, "peerChannel", map[string]any{"channel_id": int64(42)})
			}
			msg := retainedValue(t, "message", map[string]any{"id": int32(21), "message": "sample", "peer_id": peer})
			sourceWire, e := old.EncodeStrict(msg)
			if e != nil {
				t.Fatal(e)
			}
			wrong, e := latest.EncodeStrict(msg)
			if e != nil || bytes.Equal(wrong, sourceWire) {
				t.Fatal("fixture aliases not distinguishable", e)
			}
			decoded, u, e := old.Decode(sourceWire)
			if e != nil || u != nil {
				t.Fatal(u, e)
			}
			source := &switchAfterDecode{current: old, stream: kind != "difference"}
			source.rpc = func(ctx context.Context, req tl.Dynamic) (tl.Dynamic, *tl.Schema, error) {
				if req.Name == "updates.getDifference" {
					if kind != "difference" {
						return tl.Dynamic{Name: "updates.differenceEmpty", Fields: map[string]any{"date": int32(6), "seq": int32(0)}}, old, nil
					}
					source.current = latest
					return retainedValue(t, "updates.difference", map[string]any{"new_messages": []any{decoded}, "state": retainedValue(t, "updates.state", map[string]any{"pts": int32(11), "date": int32(7)})}), old, nil
				}
				if kind == "channel" && req.Name == "updates.getChannelDifference" {
					source.current = latest
					return tl.Dynamic{Name: "updates.channelDifference", Fields: map[string]any{"pts": int32(8), "final": true, "new_messages": []any{decoded}}}, old, nil
				}
				return tl.Dynamic{}, nil, errors.New("unexpected RPC " + req.Name)
			}
			source.next = func(context.Context) (tl.Dynamic, *tl.Schema, error) {
				if kind == "channel" {
					return tl.Dynamic{Name: "updateChannelTooLong", Fields: map[string]any{"channel_id": int64(42), "pts": int32(8)}}, latest, nil
				}
				source.current = latest
				return tl.Dynamic{Name: "updateNewMessage", Fields: map[string]any{"message": decoded, "pts": int32(11), "pts_count": int32(1)}}, old, nil
			}
			state, _ := updates.New(updates.Snapshot{PTS: 10, Date: 6})
			c := entities.New()
			if kind == "channel" {
				if e = state.SetChannelPTS(42, 7); e != nil {
					t.Fatal(e)
				}
				if e = c.Put(entities.Entity{Kind: entities.Channel, ID: 42, AccessHash: 77}); e != nil {
					t.Fatal(e)
				}
			}
			a, e := NewMTProtoAdapter(source, state, c, 100*time.Millisecond)
			if e != nil {
				t.Fatal(e)
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			var got []byte
			e = a.Run(ctx, func(_ context.Context, u Update) error {
				m := u.PrimaryMessage()
				if m == nil {
					return errors.New("missing message")
				}
				got = bytes.Clone(m.Raw)
				cancel()
				return nil
			})
			if !errors.Is(e, context.Canceled) || !bytes.Equal(got, sourceWire) {
				t.Fatalf("err=%v reconstructed id=%x, packet id=%x (later layer id=%x)", e, got[:min(4, len(got))], sourceWire[:4], wrong[:4])
			}
		})
	}
}

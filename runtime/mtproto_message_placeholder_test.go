package runtime

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/updates"
)

func TestNonexistentMessagesAreNotProjectedAsReceived(t *testing.T) {
	peer := retainedValue(t, "peerUser", map[string]any{"user_id": int64(42)})
	for _, tc := range []struct {
		name string
		peer bool
	}{{"without-peer", false}, {"with-peer", true}} {
		t.Run(tc.name, func(t *testing.T) {
			f := map[string]any{"id": int32(21)}
			if tc.peer {
				f["peer_id"] = peer
				f["flags"] = int32(1)
			}
			empty := retainedWire(t, retainedValue(t, "messageEmpty", f))
			if got := DecodeMTProtoMessageValue(empty); got != nil {
				t.Fatalf("nonexistent message projected: %+v", got)
			}
			w := retainedWire(t, retainedValue(t, "updateNewMessage", map[string]any{"message": empty, "pts": int32(11), "pts_count": int32(1)}))
			if got, err := DecodeMTProtoUpdate(w); err != nil || len(got) != 0 {
				t.Fatalf("unexpected typed event=%+v err=%v", got, err)
			}
		})
	}
	msg := retainedValue(t, "message", map[string]any{"id": int32(22), "peer_id": peer, "message": "real"})
	empty := retainedValue(t, "messageEmpty", map[string]any{"id": int32(21)})
	state, _ := updates.New(updates.Snapshot{PTS: 10, Date: 6})
	diff := retainedWire(t, retainedValue(t, "updates.difference", map[string]any{"new_messages": []any{empty, msg}, "state": retainedValue(t, "updates.state", map[string]any{"pts": int32(12), "date": int32(7), "qts": int32(0), "seq": int32(0)})}))
	caller := &fakeMTProtoCaller{difference: diff}
	a, e := NewMTProtoAdapter(caller, state, entities.New(), 100*time.Millisecond)
	if e != nil {
		t.Fatal(e)
	}
	var raw []string
	if e := a.OnUnhandled(func(_ context.Context, v tl.Dynamic) error {
		m, ok := v.Fields["message"].(tl.Dynamic)
		if !ok {
			t.Fatal(v)
		}
		raw = append(raw, m.Name)
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var ids []int64
	e = a.Run(ctx, func(_ context.Context, u Update) error { ids = append(ids, u.Message.ID); cancel(); return nil })
	if !errors.Is(e, context.Canceled) || !reflect.DeepEqual(raw, []string{"messageEmpty"}) || !reflect.DeepEqual(ids, []int64{22}) || state.Snapshot().PTS != 12 {
		t.Fatalf("error=%v raw=%v ids=%v state=%+v", e, raw, ids, state.Snapshot())
	}
}

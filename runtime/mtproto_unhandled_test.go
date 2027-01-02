package runtime

import (
	"context"
	"errors"
	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/updates"
	"testing"
	"time"
)

func TestUnprojectedMTProtoEventCanBeHandledWithoutDroppingFailedPage(t *testing.T) {
	raw := tl.Dynamic{Name: "updateUserName", Fields: map[string]any{"user_id": int64(44), "first_name": "Ada", "last_name": "", "usernames": []any{}}}
	caller := &fakeMTProtoCaller{difference: tl.Dynamic{Name: "updates.difference", Fields: map[string]any{"other_updates": []any{raw}, "state": tl.Dynamic{Name: "updates.state", Fields: map[string]any{"pts": int32(12), "qts": int32(0), "date": int32(6), "seq": int32(0)}}}}}
	s, _ := updates.New(updates.Snapshot{PTS: 10})
	a, _ := NewMTProtoAdapter(caller, s, entities.New(), 100*time.Millisecond)
	retry := errors.New("retry raw handler")
	n := 0
	err := a.OnUnhandled(func(ctx context.Context, v tl.Dynamic) error {
		n++
		if a.OnUnhandled(nil) == nil {
			t.Fatal("handler replaced during dispatch")
		}
		if v.Fields["first_name"] != "Ada" || v.Name != "updateUserName" {
			t.Fatal(v)
		}
		return retry
	})
	if err != nil {
		t.Fatal(err)
	}
	err = a.Run(context.Background(), func(context.Context, Update) error { t.Fatal("pretended a typed projection exists"); return nil })
	if !errors.Is(err, retry) || s.Snapshot().PTS != 10 || n != 1 {
		t.Fatal(err, n, s.Snapshot())
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a.OnUnhandled(func(_ context.Context, v tl.Dynamic) error { n++; cancel(); return nil })
	err = a.Run(ctx, func(context.Context, Update) error { return nil })
	if !errors.Is(err, context.Canceled) || n != 2 || s.Snapshot().PTS != 12 {
		t.Fatal(err, n, s.Snapshot())
	}
}

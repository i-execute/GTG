package updates

import (
	"context"
	"encoding/binary"
	"errors"
	"math"
	"strconv"
	"testing"

	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/vault"
)

func TestStateDoesNotAcceptUnpersistableCounters(t *testing.T) {
	if strconv.IntSize < 64 {
		t.Skip("out-of-range int is not representable in this build")
	}
	tooLarge64 := int64(math.MaxInt32) + 1
	large := int(tooLarge64)
	base := Snapshot{PTS: 2, QTS: 2, Date: 2, Seq: 2}
	tests := map[string]func(*State) error{
		"new":     func(*State) error { _, e := New(Snapshot{PTS: large}); return e },
		"replace": func(s *State) error { return s.Replace(Snapshot{PTS: large, QTS: 2, Date: 2, Seq: 2}) },
		"pts":     func(s *State) error { return s.ApplyPTS(large, 0) },
		"qts":     func(s *State) error { return s.ApplyQTS(large) },
		"seq":     func(s *State) error { return s.ApplySeqRange(3, large, 2) },
		"date":    func(s *State) error { return s.ApplySeqRange(0, 0, large) },
	}
	for name, run := range tests {
		t.Run(name, func(t *testing.T) {
			state, _ := New(base)
			e := run(state)
			if !errors.Is(e, ErrState) {
				t.Errorf("unpersistable counter accepted: %v", e)
			}
			if got := state.Snapshot(); got != base {
				t.Error("previous checkpoint was changed")
			}
			b := vault.New()
			defer b.Destroy()
			if e := state.Store(b, "test"); e != nil {
				t.Errorf("previous checkpoint is no longer writable: %v", e)
			}
		})
	}
}

func TestStateRejectsInvalidStoredCounterAtOpen(t *testing.T) {
	b := vault.New()
	defer b.Destroy()
	for _, version := range []byte{1, 2} {
		raw := encode(Snapshot{PTS: 1, QTS: 2, Date: 3, Seq: 4})
		binary.LittleEndian.PutUint32(raw[12:16], 1<<31)
		if version == 2 {
			raw[0] = 2
			raw = binary.LittleEndian.AppendUint32(raw, 1)
			raw = binary.LittleEndian.AppendUint64(raw, 15)
			raw = binary.LittleEndian.AppendUint32(raw, 4)
		}
		if e := b.Put("updates-marker", raw); e != nil {
			t.Fatal(e)
		}
		if _, e := Load(b, "marker"); !errors.Is(e, ErrState) {
			t.Fatalf("invalid v%d state opened: %v", version, e)
		}
	}
}
func TestInvalidDynamicCounterIsRejectedBeforeDelivery(t *testing.T) {
	s, _ := New(Snapshot{})
	deliveries := 0
	e, _ := NewEngine(s, nil, func(context.Context, tl.Dynamic) error { deliveries++; return nil })
	bad := int64(math.MaxInt32) + 1
	for _, update := range []tl.Dynamic{
		{Name: "updateShort", Fields: map[string]any{"date": bad, "update": tl.Dynamic{Name: "fixture"}}},
		{Name: "updates", Fields: map[string]any{"seq": int32(0), "date": bad, "updates": []tl.Dynamic{{Name: "fixture"}}}},
		{Name: "updateNewMessage", Fields: map[string]any{"pts": bad, "pts_count": bad}},
	} {
		if err := e.Apply(context.Background(), update); !errors.Is(err, ErrState) {
			t.Errorf("out-of-range fields accepted: %s %v", update.Name, err)
		}
	}
	if deliveries != 0 || s.Snapshot() != (Snapshot{}) {
		t.Fatal("invalid update reached handler or changed checkpoint")
	}
}

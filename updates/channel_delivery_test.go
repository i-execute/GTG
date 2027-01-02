package updates

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/vault"
)

func channelEvent(channel int64, n, count int32) tl.Dynamic {
	return tl.Dynamic{Name: "updateDeleteChannelMessages", Fields: map[string]any{"channel_id": channel, "pts": n, "pts_count": count, "messages": []any{int32(1)}}}
}
func TestIndependentChannelAndAccountCounters(t *testing.T) {
	s, _ := New(Snapshot{PTS: 100, QTS: 5})
	var got []string
	e, _ := NewEngine(s, nil, func(_ context.Context, v tl.Dynamic) error { got = append(got, v.Name); return nil })
	for _, v := range []tl.Dynamic{channelEvent(92, 5, 1), channelEvent(93, 1, 1), countedEvent("global", 101, 1), channelEvent(92, 5, 1), channelEvent(92, 6, 1)} {
		if err := e.Apply(context.Background(), v); err != nil {
			t.Fatal(err)
		}
	}
	p1, _ := s.ChannelPTS(92)
	p2, _ := s.ChannelPTS(93)
	if len(got) != 4 || p1 != 6 || p2 != 1 || s.Snapshot().PTS != 101 || s.Snapshot().QTS != 5 {
		t.Fatalf("%v %d %d %+v", got, p1, p2, s.Snapshot())
	}
}
func TestChannelDifferenceAndSavedCheckpoint(t *testing.T) {
	state, _ := New(Snapshot{PTS: 77, QTS: 2, Date: 6, Seq: 3})
	if e := state.SetChannelPTS(4, 10); e != nil {
		t.Fatal(e)
	}
	cache := entities.New()
	if e := cache.Put(entities.Entity{Kind: entities.Channel, ID: 4, AccessHash: 26}); e != nil {
		t.Fatal(e)
	}
	m := tl.Dynamic{Name: "message", Fields: map[string]any{"id": int32(21), "peer_id": tl.Dynamic{Name: "peerChannel", Fields: map[string]any{"channel_id": int64(4)}}}}
	caller := &fakeCaller{results: []tl.Dynamic{
		{Name: "updates.channelDifference", Fields: map[string]any{"pts": int32(11), "new_messages": []any{m}, "other_updates": []any{}}},
		{Name: "updates.channelDifferenceEmpty", Fields: map[string]any{"pts": int32(12), "final": true}},
	}}
	var delivered []string
	engine, _ := NewTelegramEngine(state, caller, cache, func(_ context.Context, u tl.Dynamic) error { delivered = append(delivered, u.Name); return nil })
	if e := engine.Apply(context.Background(), channelEvent(4, 13, 1)); e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(delivered, []string{"updateNewChannelMessage", "updateDeleteChannelMessages"}) || len(caller.requests) != 2 {
		t.Fatalf("deliveries=%v requests=%v", delivered, caller.requests)
	}
	for i, request := range caller.requests {
		if request.Name != "updates.getChannelDifference" || request.Fields["pts"] != int32(10+i) || request.Fields["channel"].(tl.Dynamic).Fields["channel_id"] != int64(4) {
			t.Fatalf("wrong channel request %+v", request)
		}
	}
	if state.Snapshot().PTS != 77 {
		t.Fatal("global PTS changed")
	}
	if e := state.SetChannelPTS(9, 24); e != nil {
		t.Fatal(e)
	}
	v := vault.New()
	defer v.Destroy()
	if e := state.Store(v, "owner"); e != nil {
		t.Fatal(e)
	}
	restored, e := Load(v, "owner")
	if e != nil {
		t.Fatal(e)
	}
	for key, want := range map[int64]int{4: 13, 9: 24} {
		if got, ok := restored.ChannelPTS(key); !ok || got != want {
			t.Fatalf("saved channel %d: %d", key, got)
		}
	}
	if restored.Snapshot() != state.Snapshot() {
		t.Fatal("lost global snapshot")
	}
}
func TestChannelHandlerFailureRetainsCheckpoint(t *testing.T) {
	s, _ := New(Snapshot{})
	s.SetChannelPTS(4, 10)
	failure := errors.New("retry")
	e, _ := NewEngine(s, nil, func(context.Context, tl.Dynamic) error { return failure })
	if err := e.Apply(context.Background(), channelEvent(4, 11, 1)); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if p, _ := s.ChannelPTS(4); p != 10 {
		t.Fatal(p)
	}
}
func TestNewChannelReadDoesNotConsumeFirstMessage(t *testing.T) {
	s, _ := New(Snapshot{})
	var ids []string
	eng, _ := NewEngine(s, nil, func(_ context.Context, v tl.Dynamic) error { ids = append(ids, v.Name); return nil })
	rd := tl.Dynamic{Name: "updateReadChannelInbox", Fields: map[string]any{"channel_id": int64(9), "pts": int32(5)}}
	if e := eng.Apply(context.Background(), rd); e != nil {
		t.Fatal(e)
	}
	if e := eng.Apply(context.Background(), channelEvent(9, 5, 1)); e != nil {
		t.Fatal(e)
	}
	if len(ids) != 2 {
		t.Fatal(ids)
	}
}
func TestDifferenceKeepsMessageKinds(t *testing.T) {
	plain := tl.Dynamic{Name: "message", Fields: map[string]any{"peer_id": tl.Dynamic{Name: "peerUser"}}}
	group := tl.Dynamic{Name: "message", Fields: map[string]any{"peer_id": tl.Dynamic{Name: "peerChannel"}}}
	encrypted := tl.Dynamic{Name: "encryptedMessageService"}
	other := tl.Dynamic{Name: "updateUserStatus"}
	got := differenceUpdates(tl.Dynamic{Name: "updates.difference", Fields: map[string]any{"new_messages": []any{plain, group}, "new_encrypted_messages": []any{encrypted}, "other_updates": []any{other}}})
	var kinds []string
	for _, u := range got {
		kinds = append(kinds, u.Name)
	}
	if !reflect.DeepEqual(kinds, []string{"updateNewMessage", "updateNewChannelMessage", "updateNewEncryptedMessage", "updateUserStatus"}) || got[2].Fields["message"].(tl.Dynamic).Name != encrypted.Name {
		t.Fatal(got)
	}
}

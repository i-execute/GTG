package updates

import (
	"context"
	"errors"
	"testing"

	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/vault"
)

func TestEveryAcceptedCheckpointFitsPersistence(t *testing.T) {
	const capV2 = (64509 - 24) / 12
	s, _ := New(Snapshot{PTS: 9})
	v := vault.New()
	defer v.Destroy()
	for n := 1; n <= capV2; n++ {
		if err := s.SetChannelPTS(int64(n), n); err != nil {
			t.Fatal(n, err)
		}
	}
	if err := s.Store(v, "owner"); err != nil {
		t.Fatal("last representable V2 snapshot", err)
	}
	err := s.SetChannelPTS(capV2+1, 1)
	if !errors.Is(err, ErrState) {
		t.Error("allowed change that cannot be persisted", err)
	}
	if _, ok := s.ChannelPTS(capV2 + 1); ok {
		t.Error("rejected channel visible")
	}
	if err = s.SetChannelPTS(12, 21); err != nil {
		t.Fatal("existing channel cannot advance at capacity", err)
	}
	if err = s.Store(v, "owner"); err != nil {
		t.Fatal("accepted state cannot be persisted", err)
	}
	loaded, err := Load(v, "owner")
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= capV2; i++ {
		want := i
		if i == 12 {
			want = 21
		}
		if got, ok := loaded.ChannelPTS(int64(i)); !ok || got != want {
			t.Fatal(i, got, ok, want)
		}
	}
}

func TestChannelCapacityRefusedBeforeApplicationCallback(t *testing.T) {
	const capV2 = (64509 - 24) / 12
	s, _ := New(Snapshot{})
	if e := s.EnableVaultPersistence(); e != nil {
		t.Fatal(e)
	}
	for i := 1; i <= capV2; i++ {
		if e := s.SetChannelPTS(int64(i), 1); e != nil {
			t.Fatal(e)
		}
	}
	calls := 0
	e, _ := NewEngine(s, nil, func(context.Context, tl.Dynamic) error { calls++; return nil })
	if err := e.Apply(context.Background(), channelEvent(capV2+1, 3, 1)); !errors.Is(err, ErrState) || calls != 0 {
		t.Fatal("uncommittable new channel reached handler", calls, err)
	}
	if err := e.Apply(context.Background(), channelEvent(1, 2, 1)); err != nil || calls != 1 {
		t.Fatal("existing channel failed", calls, err)
	}
}

func TestChannelCapacityReservationIsTransientAndAtomic(t *testing.T) {
	s, _ := New(Snapshot{PTS: 3})
	for n := 1; n < MaxStoredChannelCheckpoints; n++ {
		if e := s.SetChannelPTS(int64(n), 1); e != nil {
			t.Fatal(e)
		}
	}
	entered, release := make(chan struct{}), make(chan struct{})
	stop := errors.New("fixture: aborted handler")
	e, _ := NewEngine(s, nil, func(context.Context, tl.Dynamic) error { close(entered); <-release; return stop })
	done := make(chan error, 1)
	go func() { done <- e.Apply(context.Background(), channelEvent(MaxStoredChannelCheckpoints, 7, 1)) }()
	<-entered
	v := vault.New()
	defer v.Destroy()
	eStore := s.Store(v, "owner")
	eNew := s.SetChannelPTS(MaxStoredChannelCheckpoints+1, 1)
	_, seen := s.ChannelPTS(MaxStoredChannelCheckpoints)
	close(release)
	if failure := <-done; !errors.Is(failure, stop) {
		t.Fatal(failure)
	}
	if eStore != nil || !errors.Is(eNew, ErrState) || seen {
		t.Fatal("uncommitted reservation visible or overbooked", eStore, eNew, seen)
	}
	reloaded, failure := Load(v, "owner")
	if failure != nil {
		t.Fatal(failure)
	}
	if _, ok := reloaded.ChannelPTS(MaxStoredChannelCheckpoints); ok {
		t.Fatal("uncommitted reservation persisted")
	}
	if failure = s.SetChannelPTS(MaxStoredChannelCheckpoints+1, 2); failure != nil {
		t.Fatal("failed callback leaked reserved capacity", failure)
	}
}

func TestMemoryOnlyChannelCapacityUnchangedAndFailedStoreDoesNotOptIn(t *testing.T) {
	v := vault.New()
	defer v.Destroy()
	prior, _ := New(Snapshot{PTS: 100})
	if err := prior.Store(v, "owner"); err != nil {
		t.Fatal(err)
	}
	mem, _ := New(Snapshot{PTS: 31})
	for n := 1; n <= MaxStoredChannelCheckpoints+1; n++ {
		if e := mem.SetChannelPTS(int64(n), 1); e != nil {
			t.Fatal("old memory capacity lowered", n, e)
		}
	}
	if e := mem.EnableVaultPersistence(); !errors.Is(e, ErrState) {
		t.Fatal(e)
	}
	if e := mem.Store(v, "owner"); !errors.Is(e, ErrState) {
		t.Fatal(e)
	}
	if loaded, e := Load(v, "owner"); e != nil || loaded.Snapshot() != prior.Snapshot() {
		t.Fatal("failed oversized Store replaced prior cursor", e)
	}
	for n := MaxStoredChannelCheckpoints + 2; n <= 65536; n++ {
		if e := mem.SetChannelPTS(int64(n), 1); e != nil {
			t.Fatal("failed Store changed memory-only capacity", n, e)
		}
	}
	if e := mem.SetChannelPTS(65537, 1); !errors.Is(e, ErrState) {
		t.Fatal("old upper bound lost", e)
	}
	mem, _ = New(Snapshot{})
	dead := vault.New()
	dead.Destroy()
	if e := mem.Store(dead, "owner"); e == nil {
		t.Fatal("destroyed vault unexpectedly accepted Store")
	}
	for n := 1; n <= MaxStoredChannelCheckpoints+1; n++ {
		if e := mem.SetChannelPTS(int64(n), 1); e != nil {
			t.Fatal("failed target write changed capacity", n, e)
		}
	}
}

func TestRestoredStateUsesPersistentCapacity(t *testing.T) {
	v := vault.New()
	defer v.Destroy()
	s, _ := New(Snapshot{})
	if err := s.Store(v, "owner"); err != nil {
		t.Fatal(err)
	}
	r, e := Load(v, "owner")
	if e != nil {
		t.Fatal(e)
	}
	for n := 1; n <= MaxStoredChannelCheckpoints; n++ {
		if e := r.SetChannelPTS(int64(n), 1); e != nil {
			t.Fatal(n, e)
		}
	}
	if err := r.SetChannelPTS(MaxStoredChannelCheckpoints+1, 1); !errors.Is(err, ErrState) {
		t.Fatal("restored cursor silently exceeded storage", err)
	}
}

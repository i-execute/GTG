package runtime

import (
	"context"
	"errors"
	"testing"
	"time"
)

type stalledDialogueStore struct {
	*MemoryStore
	key     DialogueKey
	entered chan struct{}
	resume  chan struct{}
}

func (s *stalledDialogueStore) Save(k DialogueKey, d Dialogue) error {
	if k == s.key {
		close(s.entered)
		<-s.resume
	}
	return s.MemoryStore.Save(k, d)
}

func TestBlockedDialogueStoreRespectsOtherCallDeadlines(t *testing.T) {
	for _, op := range []string{"begin", "get", "reset", "handle"} {
		t.Run(op, func(t *testing.T) {
			first := DialogueKey{Transport: TransportBotAPI, ChatID: 1, UserID: 1}
			other := DialogueKey{Transport: TransportBotAPI, ChatID: 2, UserID: 2}
			s := &stalledDialogueStore{MemoryStore: NewMemoryStore(), key: first, entered: make(chan struct{}), resume: make(chan struct{})}
			f, err := NewFSM(s, time.Hour)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = f.Begin(context.Background(), other, "original", nil); err != nil {
				t.Fatal(err)
			}
			var handled bool
			if e := f.Transition("original", "advanced", nil, func(context.Context, *Dialogue, Update) error { handled = true; return nil }); e != nil {
				t.Fatal(e)
			}
			firstDone := make(chan error, 1)
			go func() { _, e := f.Begin(context.Background(), first, "busy", nil); firstDone <- e }()
			<-s.entered
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
			defer cancel()
			done := make(chan error, 1)
			go func() {
				var e error
				switch op {
				case "begin":
					_, e = f.Begin(ctx, other, "overwrote", nil)
				case "get":
					_, _, e = f.Get(ctx, other)
				case "reset":
					e = f.Reset(ctx, other)
				case "handle":
					_, _, e = f.Handle(ctx, other, Update{})
				}
				done <- e
			}()
			var e error
			select {
			case e = <-done:
				close(s.resume)
			case <-time.After(300 * time.Millisecond):
				close(s.resume)
				e = <-done
				t.Error("wait for another dialogue's store did not respect deadline")
			}
			if err := <-firstDone; err != nil {
				t.Fatal(err)
			}
			if !errors.Is(e, context.DeadlineExceeded) {
				t.Error("wrong wait result", e)
			}
			got, ok, e := s.Load(other)
			if e != nil || !ok || got.State != "original" || handled {
				t.Fatal("canceled operation altered other dialogue", got.State, ok, e, handled)
			}
		})
	}
}

func TestFSMUninitializedAndZeroValueMemoryStore(t *testing.T) {
	key := DialogueKey{Transport: TransportBotAPI, ChatID: 1, UserID: 1}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var f FSM
	if _, _, err := f.Get(ctx, key); !errors.Is(err, ErrFSM) {
		t.Fatal("uninitialized FSM did not fail promptly", err)
	}
	var s MemoryStore
	d := Dialogue{State: "new", UpdatedAt: time.Now(), ExpiresAt: time.Now().Add(time.Hour)}
	if err := s.Save(key, d); err != nil {
		t.Fatal(err)
	}
	got, ok, err := s.Load(key)
	if err != nil || !ok || got.State != d.State {
		t.Fatal(got, ok, err)
	}
}

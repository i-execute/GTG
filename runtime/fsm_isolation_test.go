package runtime

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestFSMSlowDialogueDoesNotBlockAnother(t *testing.T) {
	f, _ := NewFSM(NewMemoryStore(), time.Hour)
	other := DialogueKey{Transport: TransportBotAPI, ChatID: 2, UserID: 2}
	first := DialogueKey{Transport: TransportBotAPI, ChatID: 1, UserID: 1}
	ctx := context.Background()
	f.Begin(ctx, first, "slow", nil)
	entered := make(chan struct{})
	release := make(chan struct{})
	complete := make(chan error, 1)
	f.Transition("slow", "done", nil, func(context.Context, *Dialogue, Update) error { close(entered); <-release; return nil })
	go func() { _, _, e := f.Handle(ctx, first, Update{}); complete <- e }()
	<-entered
	otherDone := make(chan error, 1)
	go func() { _, e := f.Begin(ctx, other, "quick", nil); otherDone <- e }()
	select {
	case e := <-otherDone:
		close(release)
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(500 * time.Millisecond):
		close(release)
		<-complete
		t.Fatal("slow handler blocked unrelated dialogue")
	}
	if e := <-complete; e != nil {
		t.Fatal(e)
	}
}
func TestFSMSameDialogueWaitHonorsContext(t *testing.T) {
	f, _ := NewFSM(NewMemoryStore(), time.Hour)
	k := DialogueKey{Transport: TransportBotAPI, ChatID: 3, UserID: 4}
	f.Begin(context.Background(), k, "start", nil)
	entered := make(chan struct{})
	stop := make(chan struct{})
	done := make(chan error, 1)
	f.Transition("start", "next", nil, func(context.Context, *Dialogue, Update) error { close(entered); <-stop; return nil })
	go func() { _, _, e := f.Handle(context.Background(), k, Update{}); done <- e }()
	<-entered
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	wait := make(chan error, 1)
	go func() { wait <- f.Reset(ctx, k) }()
	select {
	case e := <-wait:
		close(stop)
		if !errors.Is(e, context.DeadlineExceeded) {
			t.Fatal(e)
		}
	case <-time.After(500 * time.Millisecond):
		close(stop)
		<-done
		t.Fatal("blocked operation ignored its deadline")
	}
	if e := <-done; e != nil {
		t.Fatal(e)
	}
}
func TestFSMNestedLookupSeesCommittedStateAndDoesNotDeadlock(t *testing.T) {
	f, _ := NewFSM(NewMemoryStore(), time.Hour)
	k := DialogueKey{Transport: TransportBotAPI, ChatID: 11, UserID: 12}
	ctx := context.Background()
	f.Begin(ctx, k, "start", nil)
	f.Transition("start", "done", nil, func(c context.Context, v *Dialogue, _ Update) error {
		prior, ok, err := f.Get(c, k)
		if err != nil || !ok || prior.State != "start" {
			return errors.New("uncommitted dialogue exposed")
		}
		if err := f.Reset(c, k); !errors.Is(err, ErrDialogueBusy) {
			return errors.New("nested reset not rejected")
		}
		if err := f.Transition("done", "end", nil, func(context.Context, *Dialogue, Update) error { return nil }); err != nil {
			return err
		}
		return v.Set("answered", []byte("yes"))
	})
	result, changed, err := f.Handle(ctx, k, Update{})
	if err != nil || !changed || result.State != "done" {
		t.Fatal(result, changed, err)
	}
	result, changed, err = f.Handle(ctx, k, Update{})
	if err != nil || !changed || result.State != "end" {
		t.Fatal(result, changed, err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.lanes) != 0 {
		t.Fatal("dialogue lane leak")
	}
}

package runtime

import (
	"context"
	"testing"
	"time"
)

func TestFSMHandlerCannotChangeCommittedCustomStoreAfterReturn(t *testing.T) {
	store := &borrowingDialogueStore{}
	f, err := NewFSM(store, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	key := DialogueKey{Transport: TransportBotAPI, ChatID: 19, UserID: 34}
	ctx := context.Background()
	if _, err = f.Begin(ctx, key, "start", nil); err != nil {
		t.Fatal(err)
	}
	source := []byte("original")
	var retained map[string][]byte
	err = f.Transition("start", "done", nil, func(_ context.Context, d *Dialogue, _ Update) error {
		d.Data["payload"] = source
		d.Data["tag"] = []byte("keep")
		retained = d.Data
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	out, changed, err := f.Handle(ctx, key, Update{})
	if err != nil || !changed {
		t.Fatal(changed, err)
	}
	source[0] = 'X'
	delete(retained, "tag")
	out.Data["extra"] = []byte("unrelated")
	got, ok, err := f.Get(ctx, key)
	if err != nil || !ok || got.State != "done" || len(got.Data) != 2 || string(got.Data["tag"]) != "keep" || string(got.Data["payload"]) != "original" {
		t.Fatalf("committed custom-store dialogue changed outside transition: %+v %v %v", got, ok, err)
	}
}

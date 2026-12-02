package main

import (
	"context"
	"fmt"
	"time"

	"github.com/i-execute/GTG/runtime"
)

func main() {
	store := runtime.NewMemoryStore()
	fsm, err := runtime.NewFSM(store, time.Minute)
	if err != nil {
		panic(err)
	}
	key := runtime.DialogueKey{Transport: runtime.TransportBotAPI, ChatID: 1, UserID: 2}
	if _, err := fsm.Begin(context.Background(), key, "awaiting", nil); err != nil {
		panic(err)
	}
	if err := fsm.Transition("awaiting", "complete", runtime.Text("done"), func(ctx context.Context, dialogue *runtime.Dialogue, update runtime.Update) error {
		return dialogue.Set("answer", []byte(update.PrimaryMessage().Text.String()))
	}); err != nil {
		panic(err)
	}
	update, err := runtime.DecodeBotUpdate([]byte(`{"update_id":1,"message":{"message_id":1,"date":1,"from":{"id":2,"first_name":"A","is_bot":false},"chat":{"id":1,"type":"private"},"text":"done"}}`))
	if err != nil {
		panic(err)
	}
	defer update.Release()
	result, changed, err := fsm.Handle(context.Background(), key, update)
	if err != nil || !changed || result.State != "complete" {
		panic("local fsm transition failed")
	}
	fmt.Println("fsm ok")
}

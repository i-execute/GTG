package runtime

import (
	"bytes"
	"context"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/i-execute/GTG/vault"
)

func TestFSMTransitionsCopiesAndTimeout(t *testing.T) {
	clock := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	store := NewMemoryStore()
	fsm, err := NewFSM(store, time.Minute, WithClock(func() time.Time { return clock }))
	if err != nil {
		t.Fatal(err)
	}
	key := DialogueKey{Transport: TransportBotAPI, ChatID: 1, UserID: 2}
	started, err := fsm.Begin(context.Background(), key, "name", map[string][]byte{"value": []byte("one")})
	if err != nil {
		t.Fatal(err)
	}
	started.Data["value"][0] = 'x'
	if err := fsm.Transition("name", "done", Text("go"), func(ctx context.Context, dialogue *Dialogue, update Update) error {
		return dialogue.Set("result", []byte(update.PrimaryMessage().Text.String()))
	}); err != nil {
		t.Fatal(err)
	}
	update, err := DecodeBotUpdate([]byte(`{"update_id":1,"message":{"message_id":2,"date":3,"from":{"id":2,"first_name":"A","is_bot":false},"chat":{"id":1,"type":"private"},"text":"go"}}`))
	if err != nil {
		t.Fatal(err)
	}
	result, changed, err := fsm.Handle(context.Background(), key, update)
	if err != nil || !changed || result.State != "done" {
		t.Fatalf("transition = %#v %t %v", result, changed, err)
	}
	value, ok := result.Value("value")
	if !ok || string(value) != "one" {
		t.Fatalf("data = %q %t", value, ok)
	}
	clock = clock.Add(time.Minute)
	if _, found, err := fsm.Get(context.Background(), key); err != nil || found {
		t.Fatalf("timeout = %t %v", found, err)
	}
}

func TestFSMConcurrentAndVaultStore(t *testing.T) {
	store := NewMemoryStore()
	fsm, err := NewFSM(store, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	key := DialogueKey{Transport: TransportBotAPI, ChatID: 3, UserID: 4}
	if _, err := fsm.Begin(context.Background(), key, "count", map[string][]byte{"value": []byte("0")}); err != nil {
		t.Fatal(err)
	}
	if err := fsm.Transition("count", "count", nil, func(ctx context.Context, dialogue *Dialogue, update Update) error {
		current, _ := dialogue.Value("value")
		value, err := strconv.Atoi(string(current))
		if err != nil {
			return err
		}
		return dialogue.Set("value", []byte(strconv.Itoa(value+1)))
	}); err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	for range 128 {
		group.Add(1)
		go func() {
			defer group.Done()
			if _, changed, err := fsm.Handle(context.Background(), key, Update{Transport: TransportBotAPI}); err != nil || !changed {
				t.Errorf("handle = %t %v", changed, err)
			}
		}()
	}
	group.Wait()
	result, found, err := fsm.Get(context.Background(), key)
	if err != nil || !found {
		t.Fatal(err)
	}
	value, _ := result.Value("value")
	if string(value) != "128" {
		t.Fatalf("count = %q", value)
	}

	valueVault := vault.New()
	vaultStore, err := NewVaultStore(valueVault, "fsm")
	if err != nil {
		t.Fatal(err)
	}
	vaultFSM, err := NewFSM(vaultStore, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vaultFSM.Begin(context.Background(), key, "stored", map[string][]byte{"secret": []byte("value")}); err != nil {
		t.Fatal(err)
	}
	keyData := bytes.Repeat([]byte{1}, 32)
	credential, err := vault.NewRawCredential(keyData)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := valueVault.Marshal(credential)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(encoded)
	restored, err := vault.Open(encoded, credential)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Destroy()
	restoredStore, err := NewVaultStore(restored, "fsm")
	if err != nil {
		t.Fatal(err)
	}
	dialogue, found, err := restoredStore.Load(key)
	if err != nil || !found || dialogue.State != "stored" {
		t.Fatalf("vault dialogue = %#v %t %v", dialogue, found, err)
	}
}

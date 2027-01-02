package runtime

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"github.com/i-execute/GTG/vault"
)

func TestVaultDialogueRefusesLossyCheckpoint(t *testing.T) {
	box := vault.New()
	defer box.Destroy()
	store, err := NewVaultStore(box, "checkout")
	if err != nil {
		t.Fatal(err)
	}
	key := DialogueKey{Transport: TransportMTProto, ChatID: 42, UserID: 17}
	now := time.Date(2026, 1, 1, 0, 0, 0, 123, time.UTC)
	value := Dialogue{State: "ожидание", UpdatedAt: now, ExpiresAt: now.Add(time.Hour), Data: map[string][]byte{"ключ": {0, 255}}}
	if err = store.Save(key, value); err != nil {
		t.Fatal(err)
	}
	gen := box.Generation()
	for _, tc := range []struct {
		name   string
		mutate func(*Dialogue)
	}{
		{"state", func(d *Dialogue) { d.State = State(string([]byte{0xff})) }},
		{"data-key", func(d *Dialogue) {
			d.Data = map[string][]byte{string([]byte{0xff}): []byte("first"), "�": []byte("second")}
		}},
		{"updated-before-epoch-range", func(d *Dialogue) { d.UpdatedAt = time.Date(1500, 1, 1, 0, 0, 0, 0, time.UTC) }},
		{"expires-after-epoch-range", func(d *Dialogue) { d.ExpiresAt = time.Date(2500, 1, 1, 0, 0, 0, 0, time.UTC) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := copyDialogue(value)
			tc.mutate(&d)
			if e := store.Save(key, d); !errors.Is(e, ErrFSM) {
				t.Fatalf("unrepresentable dialogue accepted: err=%v", e)
			}
			if box.Generation() != gen {
				t.Fatal("failed save changed the vault generation")
			}
			got, ok, e := store.Load(key)
			if e != nil || !ok || got.State != value.State || !got.UpdatedAt.Equal(now) || !got.ExpiresAt.Equal(value.ExpiresAt) || !bytes.Equal(got.Data["ключ"], []byte{0, 255}) {
				t.Fatalf("prior value lost, found=%v err=%v", ok, e)
			}
		})
	}
}

func TestVaultDialogueRestoresRepresentableExtremes(t *testing.T) {
	box := vault.New()
	defer box.Destroy()
	store, err := NewVaultStore(box, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	key := DialogueKey{Transport: TransportBotAPI, ChatID: 23, UserID: 34}
	min, max := int64(-1<<63), int64(1<<63-1)
	val := Dialogue{State: "� / 準備", UpdatedAt: time.Unix(0, min), ExpiresAt: time.Unix(0, max), Data: map[string][]byte{"�": {0, 255, 1}}}
	if err = store.Save(key, val); err != nil {
		t.Fatal(err)
	}
	c, err := vault.NewRawCredential(bytes.Repeat([]byte{27}, 32))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Destroy()
	encoded, err := box.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(encoded)
	reopened, err := vault.Open(encoded, c)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Destroy()
	persisted, err := NewVaultStore(reopened, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	got, ok, err := persisted.Load(key)
	if err != nil || !ok || got.State != val.State || got.UpdatedAt.UnixNano() != min || got.ExpiresAt.UnixNano() != max || !bytes.Equal(got.Data["�"], val.Data["�"]) {
		t.Fatalf("persisted value changed: found=%v err=%v", ok, err)
	}
}

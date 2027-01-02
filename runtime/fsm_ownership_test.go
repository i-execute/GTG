package runtime

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/i-execute/GTG/vault"
)

type borrowingDialogueStore struct{ value Dialogue }

func (s *borrowingDialogueStore) Load(DialogueKey) (Dialogue, bool, error) { return s.value, true, nil }
func (s *borrowingDialogueStore) Save(_ DialogueKey, v Dialogue) error     { s.value = v; return nil }
func (s *borrowingDialogueStore) Delete(DialogueKey) error                 { return nil }

func TestFSMLoadOwnershipAcrossBuiltInAndBorrowedStores(t *testing.T) {
	v := vault.New()
	defer v.Destroy()
	vs, e := NewVaultStore(v, "flow")
	if e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		name  string
		store DialogueStore
	}{{"memory", NewMemoryStore()}, {"vault", vs}, {"external-borrowed", &borrowingDialogueStore{}}} {
		t.Run(tc.name, func(t *testing.T) {
			f, e := NewFSM(tc.store, time.Hour)
			if e != nil {
				t.Fatal(e)
			}
			k := DialogueKey{Transport: TransportBotAPI, ChatID: 1, UserID: 1}
			ctx := context.Background()
			_, e = f.Begin(ctx, k, "seed", map[string][]byte{"data": []byte("safe")})
			if e != nil {
				t.Fatal(e)
			}
			a, ok, e := f.Get(ctx, k)
			if e != nil || !ok {
				t.Fatal(ok, e)
			}
			a.Data["data"][0] = 'X'
			delete(a.Data, "data")
			noChange, modified, e := f.Handle(ctx, k, Update{})
			if e != nil || modified || string(noChange.Data["data"]) != "safe" {
				t.Fatal("Get alias", modified, e)
			}
			noChange.Data["data"][0] = 'Y'
			stop := errors.New("fixture refuses")
			if e = f.Transition("seed", "done", nil, func(_ context.Context, candidate *Dialogue, _ Update) error {
				candidate.Data["data"][0] = 'Z'
				return stop
			}); e != nil {
				t.Fatal(e)
			}
			if _, _, e = f.Handle(ctx, k, Update{}); !errors.Is(e, stop) {
				t.Fatal(e)
			}
			persisted, ok, e := f.Get(ctx, k)
			if e != nil || !ok || string(persisted.Data["data"]) != "safe" {
				t.Fatal("failed handler or unmatched result mutated persistent data", ok, e)
			}
		})
	}
}

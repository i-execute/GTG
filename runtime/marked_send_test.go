package runtime

import (
	"context"
	"errors"
	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/updates"
	"testing"
	"time"
)

func TestRuntimeMarkedSendAndMentionsNeverUseAnotherPeer(t *testing.T) {
	c := entities.New()
	c.Put(entities.Entity{Kind: entities.Channel, ID: 42, AccessHash: 600})
	s, _ := updates.New(updates.Snapshot{})
	caller := &fakeMTProtoCaller{}
	a, _ := NewMTProtoAdapter(caller, s, c, time.Second)
	if err := a.Send(context.Background(), 42, Plain("private")); !errors.Is(err, entities.ErrEntity) {
		t.Fatalf("missing private user routed to channel: %v", err)
	}
	name := FormattedText{Text: "Анна", Entities: []Entity{{Type: "text_mention", Offset: 0, Length: 4, User: &User{ID: 42}}}}
	if _, e := name.MTProtoEntitiesWithCache(c); !errors.Is(e, ErrFormat) {
		t.Fatal(e)
	}
	c.Put(entities.Entity{Kind: entities.User, ID: 42, AccessHash: 700})
	c.Put(entities.Entity{Kind: entities.Chat, ID: 42})
	for _, tc := range []struct {
		id   int64
		kind string
		hash int64
	}{{42, "inputPeerUser", 700}, {-42, "inputPeerChat", 0}, {-1000000000042, "inputPeerChannel", 600}} {
		if err := a.Send(context.Background(), tc.id, name); err != nil {
			t.Fatal(err)
		}
		req := caller.calls[len(caller.calls)-1]
		wire, e := schema.Builtin().Encode(req)
		if e != nil {
			t.Fatal(e)
		}
		r, _, e := schema.Builtin().Decode(wire)
		if e != nil {
			t.Fatal(e)
		}
		peer := r.Fields["peer"].(tl.Dynamic)
		hash, _ := peer.Fields["access_hash"].(int64)
		ent := r.Fields["entities"].([]any)[0].(tl.Dynamic)
		user := ent.Fields["user_id"].(tl.Dynamic)
		if peer.Name != tc.kind || hash != tc.hash || ent.Name != "inputMessageEntityMentionName" || user.Name != "inputUser" || user.Fields["access_hash"] != int64(700) || user.Fields["user_id"] != int64(42) {
			t.Fatal(r)
		}
	}
}

package entities_test

import (
	"errors"
	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/internal/tlparse"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/vault"
	"math"
	"slices"
	"sync"
	"testing"
)

func TestNamespacesDoNotOverwriteOrBorrowHashes(t *testing.T) {
	c := entities.New()
	if err := c.Put(entities.Entity{Kind: entities.User, ID: 42, AccessHash: 77, Phone: "111", Username: "user42"}); err != nil {
		t.Fatal(err)
	}
	if err := c.Ingest(tl.Dynamic{Name: "channel", Fields: map[string]any{"id": int64(42), "min": true}}); err != nil {
		t.Fatal(err)
	}
	if rows := c.Snapshot(); len(rows) != 2 {
		t.Errorf("want two disjoint peers; snapshot = %+v", rows)
	}
	if x, ok := c.GetID(-1000000000042); !ok || x.AccessHash != 0 || x.Phone != "" || x.Username != "" || !x.Min {
		t.Errorf("channel inherited other peer data: %+v, %v", x, ok)
	}
	if who, ok := c.PeerByUsername("user42"); !ok || who.Name != "inputPeerUser" {
		t.Errorf("user resolved to wrong peer: %+v, %v", who, ok)
	}
	if _, ok := c.PeerByID(42); ok {
		t.Error("ambiguous positive raw ID silently chose a recipient")
	}
}

func TestMarkedRawTypedResolveAndDelete(t *testing.T) {
	var c entities.Cache
	for _, v := range []entities.Entity{{Kind: entities.Chat, ID: 42}, {Kind: entities.Channel, ID: 42, AccessHash: 77}, {Kind: entities.User, ID: 42, AccessHash: 55}} {
		if err := c.Put(v); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.ResolveID(42); !errors.Is(err, entities.ErrAmbiguousPeer) {
		t.Fatalf("raw lookup: %v", err)
	}
	for _, tt := range []struct {
		id   int64
		want string
		hash int64
	}{{42, "inputPeerUser", 55}, {-42, "inputPeerChat", 0}, {-1000000000042, "inputPeerChannel", 77}} {
		got, ok := c.PeerByMarkedID(tt.id)
		if !ok || got.Name != tt.want || (tt.hash != 0 && got.Fields["access_hash"] != tt.hash) {
			t.Fatalf("%d: %+v", tt.id, got)
		}
	}
	for _, id := range []int64{42, -1000000000042} {
		got, ok := c.ChannelByID(id)
		if !ok || got.Fields["access_hash"] != int64(77) {
			t.Fatalf("channel %d: %+v", id, got)
		}
	}
	if _, ok := c.ChannelByID(-42); ok {
		t.Fatal("selected channel from basic group mark")
	}
	c.Delete(42)
	if len(c.Snapshot()) != 3 {
		t.Fatal("raw ambiguity deleted an entity")
	}
	c.Delete(-42)
	if _, ok := c.GetKind(entities.Chat, 42); ok {
		t.Fatal("deleted wrong kind")
	}
	if !c.DeleteKind(entities.User, 42) || c.DeleteKind(entities.User, 42) {
		t.Fatal("typed delete")
	}
	if _, ok := c.PeerByMarkedID(42); ok {
		t.Fatal("unknown user silently became channel")
	}
	if got, ok := c.PeerByID(42); !ok || got.Name != "inputPeerChannel" {
		t.Fatal("legacy unique raw lookup")
	}
}

func TestAmbiguousAliasDoesNotSwitchRecipients(t *testing.T) {
	c := entities.New()
	a := entities.Entity{Kind: entities.User, ID: 91, AccessHash: 16, Username: "@X"}
	b := entities.Entity{Kind: entities.Channel, ID: 92, AccessHash: 18, Username: "x"}
	for _, v := range []entities.Entity{a, b} {
		if err := c.Put(v); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.ResolveUsername("@X"); !errors.Is(err, entities.ErrAmbiguousPeer) {
		t.Fatalf("alias conflict %v", err)
	}
	if _, ok := c.PeerByUsername("x"); ok {
		t.Fatal("selected one of conflicting usernames")
	}
	b.Username = "other"
	if err := c.Put(b); err != nil {
		t.Fatal(err)
	}
	if got, ok := c.GetUsername("x"); !ok || got.Kind != entities.User || got.ID != 91 {
		t.Fatalf("unrelated alias erased: %+v", got)
	}
	c.DeleteKind(entities.User, 91)
	if _, err := c.ResolveUsername("x"); !errors.Is(err, entities.ErrPeerNotFound) {
		t.Fatalf("deleted alias %v", err)
	}
	if got, ok := c.GetUsername("other"); !ok || got.Kind != entities.Channel {
		t.Fatal("unrelated alias lost")
	}
}

func TestMarkedBoundsAndLegacyCanonicalStorage(t *testing.T) {
	c := entities.New()
	cases := []struct {
		k           entities.Kind
		raw, marked int64
	}{{entities.User, 1099511627775, 1099511627775}, {entities.Chat, 999999999999, -999999999999}, {entities.Channel, 997852516352, -1997852516352}, {entities.Channel, 1002147483649, -2002147483649}, {entities.Channel, 3000000000000, -4000000000000}}
	for _, v := range cases {
		if err := c.Put(entities.Entity{ID: v.marked, Kind: v.k, AccessHash: 10}); err != nil {
			t.Fatal(err)
		}
		if got, ok := c.GetMarkedID(v.marked); !ok || got.ID != v.raw || got.Kind != v.k {
			t.Fatalf("%d: %+v", v.marked, got)
		}
	}
	for _, v := range []entities.Entity{{Kind: entities.User, ID: -42}, {Kind: entities.Chat, ID: -1000000000042}, {Kind: entities.Channel, ID: -42}, {Kind: entities.User, ID: 1099511627776}, {Kind: entities.Channel, ID: -1997852516353}, {Kind: entities.Channel, ID: -2002147483648}, {Kind: entities.Channel, ID: 3000000000001}, {Kind: entities.Channel, ID: math.MinInt64}} {
		if err := c.Put(v); !errors.Is(err, entities.ErrEntity) {
			t.Fatalf("accepted invalid %v: %v", v, err)
		}
	}
	if _, ok := c.GetMarkedID(-1000000000000); ok {
		t.Fatal("zero raw channel")
	}
}

func TestNamespaceSnapshotStoreAndObjectIngest(t *testing.T) {
	decl, err := tlparse.Parse([]byte("user#11000001 flags:# min:flags.0?true id:long access_hash:flags.1?long username:flags.2?string = User;\nchannel#11000002 flags:# min:flags.0?true id:long access_hash:flags.1?long username:flags.2?string = Chat;\nchat#11000003 id:long = Chat;"))
	if err != nil {
		t.Fatal(err)
	}
	reg, err := tlpack.Compile(decl)
	if err != nil {
		t.Fatal(err)
	}
	c := entities.New()
	for _, tt := range []struct {
		name string
		hash int64
	}{{"channel", 21}, {"chat", 0}, {"user", 23}} {
		plan, ok := reg.PlanByName(tt.name)
		if !ok {
			t.Fatal(tt.name)
		}
		value := tlpack.NewObject(plan)
		if !value.Set("id", tlpack.VInt64(42)) {
			t.Fatal("id")
		}
		if tt.hash != 0 && !value.Set("access_hash", tlpack.VInt64(tt.hash)) {
			t.Fatal("hash")
		}
		if err := c.IngestObject(value); err != nil {
			t.Fatal(err)
		}
	}
	want := []entities.Entity{{Kind: entities.User, ID: 42, AccessHash: 23}, {Kind: entities.Chat, ID: 42}, {Kind: entities.Channel, ID: 42, AccessHash: 21}}
	if got := c.Snapshot(); !slices.Equal(got, want) {
		t.Fatalf("index order: %+v", got)
	}
	v := vault.New()
	defer v.Destroy()
	if err := c.Store(v, "fixture"); err != nil {
		t.Fatal(err)
	}
	next, err := entities.Load(v, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	if got := next.Snapshot(); !slices.Equal(got, want) {
		t.Fatalf("store/load lost kind: %+v", got)
	}
}

func TestConcurrentMinUpdatesNeverBorrowOrPromoteHashes(t *testing.T) {
	c := entities.New()
	for _, kind := range []string{"user", "channel"} {
		if err := c.Ingest(tl.Dynamic{Name: kind, Fields: map[string]any{"id": int64(42), "access_hash": int64(5), "min": true}}); err != nil {
			t.Fatal(err)
		}
	}
	for _, k := range []entities.Kind{entities.User, entities.Channel} {
		v, ok := c.GetKind(k, 42)
		if !ok {
			t.Fatal(k)
		}
		if _, err := entities.InputPeer(v); err == nil {
			t.Fatalf("routed min %v", k)
		}
		if _, err := entities.InputPeerObject(nil, v); err == nil {
			t.Fatalf("compiled min %v", k)
		}
	}
	if _, ok := c.ChannelByID(42); ok {
		t.Fatal("min channel allowed as a regular inputChannel")
	}
	if err := c.Ingest(tl.Dynamic{Name: "user", Fields: map[string]any{"id": int64(42)}}); err != nil {
		t.Fatal(err)
	}
	if _, ok := c.PeerByMarkedID(42); ok {
		t.Fatal("min hash promoted into a full hash")
	}
	var wg sync.WaitGroup
	for i := range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				name := []string{"user", "channel"}[i%2]
				base := int64(101 + i%2)
				min := i >= 2
				if min {
					base += 99
				}
				if err := c.Ingest(tl.Dynamic{Name: name, Fields: map[string]any{"id": int64(42), "access_hash": base, "min": min}}); err != nil {
					t.Error(err)
					return
				}
			}
		}()
	}
	wg.Wait()
	for i, k := range []entities.Kind{entities.User, entities.Channel} {
		v, ok := c.GetKind(k, 42)
		if !ok || v.Min || v.AccessHash != int64(101+i) {
			t.Fatalf("lost full hash: %+v", v)
		}
	}
}

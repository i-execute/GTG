package secret

import (
	"context"
	"testing"
	"time"
)

func TestReadReceiptCannotPostponeExpiry(t *testing.T) {
	clock := &manualClock{now: time.Unix(1000, 0)}
	m := NewTTLManager(clock)
	m.SetDuration(5)
	m.Track(37)
	m.MarkRead(37)
	clock.now = clock.now.Add(3 * time.Second)
	m.MarkRead(37, 99)
	m.Track(37)
	clock.now = clock.now.Add(2 * time.Second)
	expired := m.Expire()
	if len(expired) != 1 || expired[0] != 37 || m.Pending() != 0 {
		t.Fatal("read deadline changed or unknown ID was tracked", expired, m.Pending())
	}
}
func TestTimerBelongsToEachSentAndReceivedMessage(t *testing.T) {
	r, a, b := newRelay(t)
	ctx := context.Background()
	sender, receiver := handshakePair(t, ctx, r, a, b)
	clock := &manualClock{now: time.Unix(1000, 0)}
	sender.ttl = NewTTLManager(clock)
	receiver.ttl = NewTTLManager(clock)
	id, err := sender.SendMessage(ctx, "local fixture", 7)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := receiver.HandleMessage(r.inboxB[len(r.inboxB)-1])
	if err != nil || decoded.RandomID != id || decoded.TTL != 7 {
		t.Fatal("message delivery", err)
	}
	receiver.ttl.SetDuration(60)
	sender.ttl.SetDuration(90)
	if err := receiver.MarkRead(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := sender.HandleMessage(r.inboxA[len(r.inboxA)-1]); err != nil {
		t.Fatal(err)
	}
	clock.now = clock.now.Add(7 * time.Second)
	for _, m := range []*TTLManager{receiver.TTL(), sender.TTL()} {
		ids := m.Expire()
		if len(ids) != 1 || ids[0] != id {
			t.Fatal("message did not use its own seven-second timer", ids)
		}
	}
}

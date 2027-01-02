package runtime

import (
	"errors"
	"testing"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func TestBoundOrdinaryReplyAcceptsHistoricalScalarWithoutFlatteningTopics(t *testing.T) {
	ds := schema.Builtin().Declarations()
	for i := range ds {
		d := &ds[i]
		if d.Name != "messages.sendMessage" {
			continue
		}
		for j := range d.Fields {
			f := &d.Fields[j]
			if f.Name == "reply_to" {
				f.Name = "reply_to_msg_id"
				f.Type = "flags.0?int"
			}
		}
	}
	active, err := tl.Build(ds)
	if err != nil {
		t.Fatal(err)
	}
	a, c := makePinnedRuntime(t, active)
	target := ReplyTarget{ChatID: 7, MessageID: 44}
	if err := a.ReplyToMessage(t.Context(), target, Plain("контекст")); err != nil {
		t.Fatal(err)
	}
	if len(c.calls) != 1 || c.calls[0].Fields["reply_to_msg_id"] != int32(44) || c.calls[0].Fields["reply_to"] != nil {
		t.Fatalf("bad ordinary legacy reply: %v", c.calls)
	}
	if _, err := active.EncodeStrict(c.calls[0]); err != nil {
		t.Fatal(err)
	}
	for _, topic := range []int64{12, 44} {
		target.TopicID = topic
		if err := a.ReplyToMessage(t.Context(), target, Plain("тема")); !errors.Is(err, ErrMTProto) {
			t.Fatalf("lost topic %d: %v", topic, err)
		}
		if err := a.SendToTopic(t.Context(), 7, topic, Plain("тема")); !errors.Is(err, ErrMTProto) {
			t.Fatalf("lost topic %d: %v", topic, err)
		}
	}
	if len(c.calls) != 1 {
		t.Fatal("unsupported topic was sent")
	}
	c.active = schema.Builtin()
	target.TopicID = 12
	if err := a.ReplyToMessage(t.Context(), target, Plain("тема")); err != nil {
		t.Fatal(err)
	}
	q := c.calls[1]
	if r := q.Fields["reply_to"].(tl.Dynamic); r.Fields["top_msg_id"] != int32(12) || r.Fields["reply_to_msg_id"] != int32(44) || q.Fields["reply_to_msg_id"] != nil {
		t.Fatal(q)
	}
}

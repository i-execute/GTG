package runtime

import (
	"math"
	"reflect"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/tl"
)

type mediaDelivery struct {
	topic                  int64
	explicit               tl.Dynamic
	caption, above, silent bool
}

func (d *mediaDelivery) merge(m *Message, to tl.Dynamic, cache *entities.Cache, strictTopic bool) error {
	sourceTopic := m.IsTopicMessage && (strictTopic || m.Reply != nil || m.Chat.ID != 0 && m.Chat.ID == inputPeerMarkedID(to))
	if sourceTopic {
		t := m.MessageThreadID
		if t <= 0 || t > math.MaxInt32 || d.topic != 0 && d.topic != t {
			return ErrInputMedia
		}
		if t > 1 && (m.Chat.ID == 0 || inputPeerMarkedID(to) != m.Chat.ID) {
			return ErrInputMedia
		}
		d.topic = t
	}
	if len(m.Caption) > 0 || m.CaptionAboveMedia {
		if d.caption && d.above != m.CaptionAboveMedia {
			return ErrInputMedia
		}
		d.caption, d.above = true, m.CaptionAboveMedia
	}
	d.silent = d.silent || m.Silent
	if d.topic > 1 && (d.explicit.Name == "inputReplyToStory" || m.Reply != nil && m.Reply.StoryID != 0) {
		return ErrInputMedia
	}
	if m.Reply == nil {
		return nil
	}
	reply, e := replyToTL(m, to, cache)
	if e != nil {
		return e
	}
	if m.IsTopicMessage && reply.Name == "inputReplyToMessage" && reply.Fields["reply_to_msg_id"] == int32(m.MessageThreadID) && len(reply.Fields) == 1 {
		return nil
	}
	if d.explicit.Name != "" && !reflect.DeepEqual(d.explicit, reply) {
		return ErrInputMedia
	}
	d.explicit = reply
	return nil
}

func (d mediaDelivery) apply(fields map[string]any) int32 {
	var flags int32
	reply := d.explicit
	if d.topic > 1 {
		if reply.Name == "" {
			reply = tl.Dynamic{Name: "inputReplyToMessage", Fields: map[string]any{"reply_to_msg_id": int32(d.topic)}}
		} else if reply.Fields["reply_to_msg_id"] != int32(d.topic) {
			reply.Fields["top_msg_id"] = int32(d.topic)
		} else {
			delete(reply.Fields, "top_msg_id")
		}
	} else if d.topic == 1 && reply.Name == "inputReplyToMessage" {
		delete(reply.Fields, "top_msg_id")
	}
	if reply.Name != "" {
		fields["reply_to"] = reply
		flags |= 1
	}
	if d.silent {
		fields["silent"] = true
		flags |= 1 << 5
	}
	if d.above {
		fields["invert_media"] = true
		flags |= 1 << 16
	}
	return flags
}

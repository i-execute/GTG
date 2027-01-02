package runtime

import (
	"testing"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func TestLegacyRecipientRequiresItsOwnSchemaAndUnambiguousDirection(t *testing.T) {
	ds := []tl.Declaration{
		{Name: "peerUser", Constructor: 1, Result: "Peer", Fields: []tl.Field{{Name: "user_id", Type: "int", Flag: -1}}},
		{Name: "message", Constructor: 2, Result: "Message", Fields: []tl.Field{{Name: "flags", Type: "#", Flag: -1}, {Name: "out", Type: "flags.1?true", Flag: 1}, {Name: "id", Type: "int", Flag: -1}, {Name: "from_id", Type: "flags.8?int", Flag: 8}, {Name: "to_id", Type: "Peer", Flag: -1}, {Name: "reply_to_msg_id", Type: "flags.3?int", Flag: 3}, {Name: "message", Type: "string", Flag: -1}}},
	}
	s, e := tl.Build(ds)
	if e != nil {
		t.Fatal(e)
	}
	v := tl.Dynamic{Name: "message", Fields: map[string]any{"id": int32(21), "message": "sample", "reply_to_msg_id": int32(8), "from_id": int32(42), "to_id": tl.Dynamic{Name: "peerUser", Fields: map[string]any{"user_id": int32(65)}}}}
	for _, out := range []bool{false, true} {
		if out {
			v.Fields["out"] = true
		}
		m := DecodeMTProtoMessageWithSchema(v, s)
		want := int64(42)
		if out {
			want = 65
		}
		if m == nil || m.Chat.ID != want || m.From == nil || m.From.ID != 42 || m.Reply == nil || m.Reply.MessageID != 8 || m.Outgoing != out {
			t.Fatalf("out=%t got=%+v", out, m)
		}
		b, encodeErr := s.EncodeStrict(v)
		if encodeErr != nil {
			t.Fatal(encodeErr)
		}
		if string(m.Raw) != string(b) {
			t.Fatal("original source lost")
		}
		if DecodeMTProtoMessageWithSchema(v, schema.Builtin()) != nil {
			t.Fatal("legacy shape accepted as modern")
		}
	}
	delete(v.Fields, "out")
	delete(v.Fields, "from_id")
	if DecodeMTProtoMessageWithSchema(v, s) != nil {
		t.Fatal("recipient incorrectly treated as sender")
	}
	v.Fields["from_id"] = int32(-7)
	if DecodeMTProtoMessageWithSchema(v, s) != nil {
		t.Fatal("invalid sender accepted")
	}
	v.Fields["from_id"] = int32(42)
	v.Fields["peer_id"] = true
	if DecodeMTProtoMessageWithSchema(v, s) != nil {
		t.Fatal("malformed modern peer fell back to old recipient")
	}
}

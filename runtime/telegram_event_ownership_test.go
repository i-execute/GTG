package runtime

import (
	"bytes"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func TestCopiedPhotoAndAttributesSurviveSourceReuse(t *testing.T) {
	raw := []byte(`{"update_id":4,"message":{"message_id":7,"date":1,"chat":{"id":16,"type":"private"},"photo":[{"file_id":"f","file_unique_id":"u","width":1,"height":2}],"extra":[{"k":"old"}]}}`)
	event, e := DecodeBotUpdate(raw)
	if e != nil {
		t.Fatal(e)
	}
	saved := event.Copy()
	event.Message.Attrs["extra"].([]any)[0].(map[string]any)["k"] = "different"
	clear(raw)
	event.Release()
	if saved.Message.Attrs["extra"].([]any)[0].(map[string]any)["k"] != "old" || !bytes.Contains(saved.Message.Media.Photo.Sizes[0].Raw, []byte(`"file_id":"f"`)) {
		t.Fatal("copied event retains input storage")
	}
}
func TestCopiedReactionOwnsChat(t *testing.T) {
	raw := []byte(`{"update_id":1,"message_reaction":{"chat":{"id":2,"type":"private","title":"chat"},"message_id":3,"new_reaction":[]}}`)
	event, e := DecodeBotUpdate(raw)
	if e != nil {
		t.Fatal(e)
	}
	saved := event.Copy()
	clear(raw)
	if saved.Reactions.Chat.Title.String() != "chat" || saved.Reactions.Chat.Type.String() != "private" {
		t.Fatal("chat still borrows raw input")
	}
}
func TestCopiedMTProtoRawFieldsIndependent(t *testing.T) {
	reference := []byte{7, 9}
	source := tl.Dynamic{Name: "root", Fields: map[string]any{"items": []any{tl.Dynamic{Name: "child", Fields: map[string]any{"reference": reference}}}}}
	poll := &PollMedia{Source: source}
	e := Update{Message: &Message{Attrs: source.Fields, Media: &Media{Source: source, Poll: poll}}}
	saved := e.Copy()
	reference[0] = 255
	delete(source.Fields, "items")
	for _, m := range []map[string]any{saved.Message.Attrs, saved.Message.Media.Source.Fields, saved.Message.Media.Poll.Source.Fields} {
		items, _ := m["items"].([]any)
		if len(items) != 1 || items[0].(tl.Dynamic).Fields["reference"].([]byte)[0] != 7 {
			t.Fatal("raw metadata ownership not preserved")
		}
	}
}

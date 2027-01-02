package runtime

import (
	"testing"

	"github.com/i-execute/GTG/internal/bootstrap"
)

func TestBotMessageLazyAccess(t *testing.T) {
	payload := []byte(`{"message_id":12,"date":1700000000,"text":"hello","from":{"id":7,"username":"owner"},"chat":{"id":99,"type":"private"},"caption":"cap"}`)
	message := decodeMessage(payload)
	if message == nil {
		t.Fatal("decode failed")
	}
	if got := message.Get("text"); got != "hello" {
		t.Fatalf("text = %#v", got)
	}
	if got := message.Get("caption"); got != "cap" {
		t.Fatalf("caption = %#v", got)
	}
	if got := message.Get("message_id"); got != float64(12) {
		t.Fatalf("message_id = %#v", got)
	}
	sender, ok := message.Get("sender").(*User)
	if !ok || sender.ID != 7 {
		t.Fatalf("sender = %#v", message.Get("sender"))
	}
	if message.Sender() == nil || message.Sender().ID != 7 {
		t.Fatalf("Sender() = %#v", message.Sender())
	}
	if got := message.Get("nope"); got != nil {
		t.Fatalf("nope = %#v", got)
	}
	if got := message.Get("id"); got != int64(12) {
		t.Fatalf("struct id = %#v", got)
	}
}

func TestMTProtoMessageLazyAccess(t *testing.T) {
	peer, err := bootstrap.FakeDynamic("peerUser", map[string]any{"user_id": int64(55)})
	if err != nil {
		t.Fatal(err)
	}
	value, err := bootstrap.FakeDynamic("message", map[string]any{
		"id":      int32(3),
		"date":    int32(100),
		"message": "hi",
		"peer_id": peer,
	})
	if err != nil {
		t.Fatal(err)
	}
	message := DecodeMTProtoMessageValue(value)
	if message == nil {
		t.Fatal("decode failed")
	}
	if got := message.Get("message"); got != "hi" {
		t.Fatalf("message = %#v", got)
	}
	if got := message.Get("id"); got != int32(3) && got != int64(3) {
		t.Fatalf("id = %#v", got)
	}
	if len(message.Attrs) == 0 {
		t.Fatal("attrs must carry the source fields")
	}
	if got := message.Get("media"); got != nil {
		t.Fatalf("text message must not expose media: %#v", got)
	}
}

func TestMessageGetOnNil(t *testing.T) {
	var message *Message
	if message.Get("text") != nil || message.Sender() != nil {
		t.Fatal("nil message must answer nil")
	}
}

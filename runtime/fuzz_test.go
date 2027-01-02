package runtime

import (
	"testing"

	"github.com/i-execute/GTG/tl"
)

func FuzzDecodeBotUpdate(f *testing.F) {
	f.Add([]byte(`{"update_id":1,"message":{"message_id":1,"date":1,"chat":{"id":1,"type":"private"},"text":"hello"}}`))
	f.Add([]byte(`{"update_id":2,"callback_query":{"id":"id","from":{"id":1,"first_name":"A","is_bot":false},"data":"x"}}`))
	f.Add([]byte(`{`))
	f.Fuzz(func(t *testing.T, data []byte) {
		update, err := DecodeBotUpdate(data)
		if err != nil {
			return
		}
		if update.Transport != TransportBotAPI || update.Raw == nil || update.ID < 0 {
			t.Fatalf("invalid accepted update %#v", update)
		}
		copy := update.Copy()
		update.Release()
		if copy.Transport != TransportBotAPI || copy.ID < 0 {
			t.Fatalf("invalid copied update %#v", copy)
		}
		copy.Release()
	})
}

func FuzzDecodeMTProtoMessage(f *testing.F) {
	f.Add(int32(1), "image/webp", "hello", int32(0))
	f.Add(int32(2), "video/mp4", "", int32(1<<9))
	f.Add(int32(3), "audio/ogg", "voice", int32(1<<8))
	f.Add(int32(4), "application/x-tgsdocument", "", int32(1<<9))
	f.Fuzz(func(t *testing.T, id int32, mime string, text string, flags int32) {
		fields := map[string]any{
			"id":      id,
			"peer_id": tl.Dynamic{Name: "peerUser", Fields: map[string]any{"user_id": int64(2)}},
			"date":    int32(1),
			"message": text,
		}
		if flags&(1<<9) != 0 {
			fields["flags"] = flags
			fields["media"] = tl.Dynamic{Name: "messageMediaDocument", Fields: map[string]any{
				"flags": int32(1),
				"document": tl.Dynamic{Name: "document", Fields: map[string]any{
					"flags": int32(0), "id": int64(1), "access_hash": int64(2), "file_reference": []byte{1},
					"date": int32(1), "mime_type": mime, "size": int64(10), "dc_id": int32(1),
					"attributes": []any{tl.Dynamic{Name: "documentAttributeSticker", Fields: map[string]any{"alt": "a", "stickerset": tl.Dynamic{Name: "inputStickerSetEmpty", Fields: map[string]any{}}}}},
				}},
			}}
		}
		message := DecodeMTProtoMessageValue(tl.Dynamic{Name: "message", Fields: fields})
		if message == nil {
			return
		}
		if message.ID != int64(id) || message.Chat.ID == 0 {
			t.Fatalf("invalid accepted message %#v", message)
		}
		if message.Kind == KindSticker {
			if _, err := InputMediaFromMessage(message); err != nil {
				t.Fatalf("sticker input rejected: %v", err)
			}
		}
		update := Update{Transport: TransportMTProto, Message: message}
		copied := update.Copy()
		if copied.Message == nil || copied.Message.Kind != message.Kind {
			t.Fatalf("copy mismatch %#v", copied.Message)
		}
		copied.Release()
	})
}

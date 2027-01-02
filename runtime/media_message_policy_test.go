package runtime

import (
	"errors"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func TestMessageMediaPolicyAndLayoutSurviveBothTransports(t *testing.T) {
	base := retainedValue(t, "messageMediaGeo", map[string]any{"geo": retainedValue(t, "geoPoint", map[string]any{"lat": 51., "long": 4.})})
	test := func(t *testing.T, m *Message, protected bool) {
		t.Helper()
		if m == nil || !m.CaptionAboveMedia || m.HasProtectedContent != protected {
			t.Fatal(m)
		}
		m = (Update{Message: m}).Copy().Message
		m.Attrs = nil
		media, err := InputMediaFromMessage(m)
		if protected {
			if !errors.Is(err, ErrInputMedia) {
				t.Fatalf("protected content, err=%v", err)
			}
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		req, err := BuildSendMediaRequest(tl.Dynamic{Name: "inputPeerSelf"}, m, media, 77)
		if err != nil {
			t.Fatal(err)
		}
		if got := retainedWire(t, req).Fields["invert_media"]; got != true {
			t.Fatalf("caption below, invert_media=%v", got)
		}
	}
	for _, protected := range []bool{false, true} {
		f := map[string]any{"id": int32(1), "peer_id": retainedValue(t, "peerUser", map[string]any{"user_id": int64(2)}), "message": "caption", "media": base, "invert_media": true}
		bot := `{"message_id":1,"chat":{"id":2},"location":{"latitude":51,"longitude":4},"caption":"caption","show_caption_above_media":true`
		if protected {
			f["noforwards"] = true
			bot += `,"has_protected_content":true`
		}
		test(t, DecodeMTProtoMessageValue(retainedWire(t, retainedValue(t, "message", f))), protected)
		test(t, decodeBot(t, bot+"}"), protected)
	}
}

package runtime

import (
	"encoding/hex"
	"math"
	"testing"

	"github.com/i-execute/GTG/schema"
)

func TestFractionalVideoDurationFromNativeWire(t *testing.T) {
	for _, tc := range []struct {
		name    string
		seconds float64
		kind    MessageKind
	}{
		{"video", 12.625, KindVideo}, {"round", 0.125, KindVideoNote}, {"animated", 10.999, KindAnimation}, {"video-sticker", 1.5, KindSticker},
	} {
		t.Run(tc.name, func(t *testing.T) {
			attr := retainedValue(t, "documentAttributeVideo", map[string]any{"duration": tc.seconds, "w": int32(320), "h": int32(320)})
			attrs := []any{attr}
			if tc.kind == KindVideoNote {
				attr.Fields["round_message"] = true
			}
			if tc.kind == KindAnimation {
				attrs = append(attrs, retainedValue(t, "documentAttributeAnimated", nil))
			}
			if tc.kind == KindSticker {
				attrs = append(attrs, retainedValue(t, "documentAttributeSticker", map[string]any{"alt": "clip", "stickerset": retainedValue(t, "inputStickerSetEmpty", nil)}))
			}
			doc := retainedMovie(t)
			doc.Fields["attributes"] = attrs
			msg := retainedMessage(t, retainedValue(t, "messageMediaDocument", map[string]any{"document": doc}), false)
			var got *DocumentMedia
			switch tc.kind {
			case KindVideo:
				got = msg.Video()
			case KindVideoNote:
				got = msg.VideoNote()
			case KindAnimation:
				got = msg.Animation()
			case KindSticker:
				got = msg.Sticker()
			}
			if got == nil || msg.Kind != tc.kind || got.Duration != int64(tc.seconds) || got.DurationSeconds != tc.seconds {
				t.Fatalf("kind=%v got=%+v want=%g", msg.Kind, got, tc.seconds)
			}
			native := retainedWire(t, attr)
			if d := native.Fields["duration"]; d != tc.seconds {
				t.Fatalf("wire duration =%T %v", d, d)
			}
		})
	}
}

func TestIndependentFractionalVideoWire(t *testing.T) {
	const wire = "d3b9007600020000000000001100000022175159070000000000000000dfba6504636c6970000000d9ccd85241000000d8c4d48f0000000007000000000000000b000000000000000178000000dfba6509766964656f2f6d7034000041010000000000000200000015c4b51c01000000487cc54302000000000000000040294040010000b4000000"
	b, e := hex.DecodeString(wire)
	if e != nil {
		t.Fatal(e)
	}
	src, u, e := schema.Builtin().Decode(b)
	if e != nil || u != nil {
		t.Fatal(e, u)
	}
	m := DecodeMTProtoMessageValue(src)
	if m == nil || m.Video() == nil || m.Video().DurationSeconds != 12.625 || m.Video().Duration != 12 || m.Video().Width != 320 {
		t.Fatalf("independent video = %+v", m)
	}
}

func TestNativeMediaTypeComesFromAttributeNotDuration(t *testing.T) {
	for _, tc := range []struct {
		name    string
		value   any
		want    MessageKind
		seconds float64
		whole   int64
	}{
		{"documentAttributeAudio", int32(0), KindAudio, 0, 0}, {"documentAttributeVideo", 0.0, KindVideo, 0, 0}, {"documentAttributeVideo", 0.375, KindVideo, 0.375, 0}, {"documentAttributeVideo", math.NaN(), KindVideo, 0, 0}, {"documentAttributeVideo", math.Inf(1), KindVideo, 0, 0}, {"documentAttributeVideo", -3.25, KindVideo, 0, 0}, {"documentAttributeVideo", float64(1 << 63), KindVideo, float64(1 << 63), math.MaxInt64},
	} {
		doc := retainedMovie(t)
		attr := map[string]any{"duration": tc.value}
		if tc.want == KindVideo {
			attr["w"] = int32(0)
			attr["h"] = int32(0)
		}
		doc.Fields["attributes"] = []any{retainedValue(t, tc.name, attr)}
		m := retainedMessage(t, retainedValue(t, "messageMediaDocument", map[string]any{"document": doc}), false)
		if m.Kind != tc.want || m.Media.Document == nil || m.Media.Document.DurationSeconds != tc.seconds || m.Media.Document.Duration != tc.whole {
			t.Fatalf("%v: kind=%v media=%+v", tc, m.Kind, m.Media)
		}
	}
	m := decodeBot(t, `{"message_id":1,"date":1,"chat":{"id":2,"type":"private"},"video":{"file_id":"f","file_unique_id":"u","duration":12,"width":2,"height":3}}`)
	if d := m.Video(); d == nil || d.DurationSeconds != 12 || d.Duration != 12 {
		t.Fatalf("bot video = %+v", m)
	}
}

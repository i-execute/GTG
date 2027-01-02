package runtime

import (
	"errors"
	"testing"
)

func TestBotLivePhotoNotDowngradedToCompatibilityStill(t *testing.T) {
	m := decodeBot(t, `{"message_id":19,"date":2,"chat":{"id":7,"type":"private"},"photo":[{"file_id":"STILL","file_unique_id":"S","width":900,"height":700}],"live_photo":{"file_id":"CLIP","file_unique_id":"C","width":900,"height":700,"duration":2,"mime_type":"video/mp4","file_size":128},"has_media_spoiler":true,"caption":"one"}`)
	p := m.Photo()
	if p == nil || !p.Live || string(p.FileID) != "STILL" || !p.HasSpoiler || p.Clip == nil || p.Clip.FileID.String() != "CLIP" || p.Clip.DurationSeconds != 2 || p.Clip.Size != 128 {
		t.Fatalf("photo lost live metadata: %+v", p)
	}
	if _, e := InputMediaFromMessage(m); !errors.Is(e, ErrInputMedia) {
		t.Fatalf("synthesized a native document out of HTTP-only identifiers: %v", e)
	}
}

func TestLiveMotionPairOwnsVideoMetadataWhenCopied(t *testing.T) {
	doc := retainedMovie(t)
	a := retainedValue(t, "documentAttributeVideo", map[string]any{"duration": 2.25, "w": int32(900), "h": int32(700)})
	doc.Fields["attributes"] = []any{a}
	m := retainedMessage(t, retainedValue(t, "messageMediaPhoto", map[string]any{"photo": retainedPhoto(t), "live_photo": true, "video": doc}), false)
	p := m.Photo()
	if p == nil || !p.Live || p.Clip == nil || p.Clip.ID != 55 || p.Clip.DurationSeconds != 2.25 {
		t.Fatalf("native live photo: %+v", p)
	}
	owned := (Update{Message: m}).Copy()
	p.Clip.FileReference[0] = 0
	if c := owned.Message.Photo().Clip; c == nil || c.FileReference[0] != 9 {
		t.Fatal("motion clip aliases decoded event")
	}
	m = decodeBot(t, `{"message_id":19,"date":2,"chat":{"id":7,"type":"private"},"live_photo":{"file_id":"CLIP","file_unique_id":"C","width":900,"height":700,"duration":2,"photo":[{"file_id":"STILL","file_unique_id":"S","width":400,"height":300}]}}`)
	p = m.Photo()
	if p == nil || !p.Live || p.FileID.String() != "STILL" || p.Clip == nil || p.Clip.FileID.String() != "CLIP" {
		t.Fatalf("nested image missing: %+v", p)
	}
	owned = (Update{Message: m}).Copy()
	p.Clip.FileID[0] = '?'
	if owned.Message.Photo().Clip.FileID.String() != "CLIP" {
		t.Fatal("copied Bot API clip aliases source")
	}
}

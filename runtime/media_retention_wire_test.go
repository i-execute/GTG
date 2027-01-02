package runtime

import (
	"bytes"
	"errors"
	"math"
	"testing"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func retainedValue(t *testing.T, name string, fields map[string]any) tl.Dynamic {
	t.Helper()
	v, e := bootstrap.FakeDynamic(name, fields)
	if e != nil {
		t.Fatal(e)
	}
	return v
}

func retainedWire(t *testing.T, v tl.Dynamic) tl.Dynamic {
	t.Helper()
	s := schema.Builtin()
	data, e := s.Encode(v)
	if e != nil {
		t.Fatalf("%s: %v", v.Name, e)
	}
	decoded, u, e := s.Decode(data)
	if e != nil || u != nil {
		t.Fatalf("decode: %v %v", u, e)
	}
	return decoded
}

func retainedPhoto(t *testing.T) tl.Dynamic {
	return retainedValue(t, "photo", map[string]any{"id": int64(44), "access_hash": int64(77), "file_reference": []byte{4, 5}})
}

func retainedMovie(t *testing.T) tl.Dynamic {
	return retainedValue(t, "document", map[string]any{"id": int64(55), "access_hash": int64(88), "file_reference": []byte{9, 8, 7}, "mime_type": "video/mp4"})
}

func retainedMessage(t *testing.T, media tl.Dynamic, protected bool) *Message {
	t.Helper()
	peer := retainedValue(t, "peerUser", map[string]any{"user_id": int64(7)})
	f := map[string]any{"flags": int32(1 << 9), "id": int32(6), "peer_id": peer, "media": media, "message": "ok"}
	if protected {
		f["noforwards"] = true
		f["flags"] = int32(1<<9 | 1<<26)
	}
	msg := DecodeMTProtoMessageValue(retainedWire(t, retainedValue(t, "message", f)))
	if msg == nil {
		t.Fatal("missing message")
	}
	return msg
}

func TestTTLMediaReferenceWire(t *testing.T) {
	for _, tc := range []struct {
		name           string
		ttl            int32
		live, document bool
	}{
		{"zero", 0, false, false}, {"timed-photo", 30, false, false}, {"view-once-photo", math.MaxInt32, false, false}, {"live-photo", 25, true, false}, {"view-once-document", math.MaxInt32, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			name := "messageMediaPhoto"
			flags := int32(1 | 1<<2 | 1<<3)
			f := map[string]any{"photo": retainedPhoto(t), "spoiler": true, "ttl_seconds": tc.ttl}
			if tc.live {
				flags |= 1 << 4
				f["live_photo"] = true
				f["video"] = retainedMovie(t)
			}
			if tc.document {
				name = "messageMediaDocument"
				flags = 1 | 1<<2 | 1<<4 | 1<<9 | 1<<10
				delete(f, "photo")
				f["document"] = retainedMovie(t)
				f["video_cover"] = retainedPhoto(t)
				f["video_timestamp"] = int32(4)
			}
			f["flags"] = flags
			msg := retainedMessage(t, retainedValue(t, name, f), false)
			in, e := InputMediaFromMessage(msg)
			if e != nil {
				t.Fatal(e)
			}
			out := retainedWire(t, in)
			if out.Fields["ttl_seconds"] != tc.ttl || out.Fields["spoiler"] != true {
				t.Fatalf("lost TTL/spoiler: %+v", out)
			}
			if tc.live {
				video, ok := out.Fields["video"].(tl.Dynamic)
				if out.Fields["live_photo"] != true || !ok || video.Name != "inputDocument" || video.Fields["id"] != int64(55) || video.Fields["access_hash"] != int64(88) || !bytes.Equal(video.Fields["file_reference"].([]byte), []byte{9, 8, 7}) {
					t.Fatalf("wrong clip: %+v", out)
				}
			}
			if tc.document {
				cover, ok := out.Fields["video_cover"].(tl.Dynamic)
				if !ok || cover.Name != "inputPhoto" || cover.Fields["id"] != int64(44) || out.Fields["video_timestamp"] != int32(4) {
					t.Fatalf("lost cover/timestamp: %+v", out)
				}
			}
		})
	}
}

func TestInputMediaRefusesInvalidRestrictions(t *testing.T) {
	f := map[string]any{"flags": int32(1), "photo": retainedPhoto(t)}
	m := retainedValue(t, "messageMediaPhoto", f)
	t.Run("protected", func(t *testing.T) {
		if _, e := InputMediaFromMessage(retainedMessage(t, m, true)); !errors.Is(e, ErrInputMedia) {
			t.Fatal(e)
		}
	})
	for _, x := range []struct {
		name string
		key  string
		val  any
	}{{"negative-ttl", "ttl_seconds", int32(-1)}, {"oversize-ttl", "ttl_seconds", int64(math.MaxInt32) + 1}, {"string-ttl", "ttl_seconds", "7"}, {"live-without-video", "live_photo", true}, {"empty-clip", "video", tl.Dynamic{Name: "documentEmpty", Fields: map[string]any{"id": int64(5)}}}} {
		t.Run(x.name, func(t *testing.T) {
			msg := retainedMessage(t, m, false)
			msg.Media.Source.Fields[x.key] = x.val
			if _, e := InputMediaFromMessage(msg); !errors.Is(e, ErrInputMedia) {
				t.Fatalf("expected refusal, got %v", e)
			}
		})
	}
}

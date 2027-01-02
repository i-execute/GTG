package runtime

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/i-execute/GTG/botapi"
	"github.com/i-execute/GTG/tl"
)

func botUpdate(message string) []byte {
	return []byte(`{"update_id":1,"message":` + message + `}`)
}

func decodeBot(t *testing.T, message string) *Message {
	t.Helper()
	update, err := DecodeBotUpdate(botUpdate(message))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	return update.Message
}

func dvalue(name string, fields map[string]any) tl.Dynamic {
	return tl.Dynamic{Name: name, Fields: fields}
}

func TestBotMediaMatrix(t *testing.T) {
	cases := []struct {
		name    string
		message string
		kind    MessageKind
		check   func(*testing.T, *Message)
	}{
		{"text-entities", `{"message_id":1,"date":1,"chat":{"id":2,"type":"private"},"text":"hi","entities":[{"type":"bold","offset":0,"length":2},{"type":"text_link","offset":0,"length":2,"url":"https://e.io"},{"type":"text_mention","offset":0,"length":1,"user":{"id":9,"first_name":"U"}},{"type":"custom_emoji","offset":0,"length":1,"custom_emoji_id":"742"}]}`, KindText, func(t *testing.T, m *Message) {
			if len(m.Entities) != 4 || m.Entities[0].Type != "bold" || m.Entities[2].User == nil || m.Entities[3].CustomEmojiID != "742" {
				t.Fatalf("entities %#v", m.Entities)
			}
		}},
		{"sticker-static", `{"message_id":2,"date":1,"chat":{"id":2,"type":"private"},"sticker":{"file_id":"f1","file_unique_id":"u1","type":"static","width":512,"height":512,"emoji":"😀"}}`, KindSticker, func(t *testing.T, m *Message) {
			s := m.Sticker()
			if s == nil || !s.Sticker || string(s.StickerFormat) != "static" || string(s.FileID) != "f1" {
				t.Fatalf("sticker %#v", s)
			}
		}},
		{"sticker-animated", `{"message_id":3,"date":1,"chat":{"id":2,"type":"private"},"sticker":{"file_id":"f2","file_unique_id":"u2","is_animated":true,"width":512,"height":512}}`, KindSticker, func(t *testing.T, m *Message) {
			if s := m.Sticker(); s == nil || string(s.StickerFormat) != "animated" {
				t.Fatalf("sticker %#v", s)
			}
		}},
		{"sticker-video", `{"message_id":4,"date":1,"chat":{"id":2,"type":"private"},"sticker":{"file_id":"f3","file_unique_id":"u3","is_video":true,"width":512,"height":512}}`, KindSticker, func(t *testing.T, m *Message) {
			if s := m.Sticker(); s == nil || string(s.StickerFormat) != "video" {
				t.Fatalf("sticker %#v", s)
			}
		}},
		{"sticker-emoji", `{"message_id":5,"date":1,"chat":{"id":2,"type":"private"},"sticker":{"file_id":"f4","file_unique_id":"u4","type":"custom_emoji","custom_emoji_id":"99","width":100,"height":100}}`, KindSticker, func(t *testing.T, m *Message) {
			if s := m.Sticker(); s == nil || !s.Emoji || string(s.StickerFormat) != "emoji" {
				t.Fatalf("sticker %#v", s)
			}
		}},
		{"gif", `{"message_id":6,"date":1,"chat":{"id":2,"type":"private"},"animation":{"file_id":"a1","file_unique_id":"au1","file_name":"fun.gif","mime_type":"video/mp4","width":480,"height":270,"duration":3}}`, KindAnimation, func(t *testing.T, m *Message) {
			a := m.Animation()
			if a == nil || !a.Animated || string(a.Name) != "fun.gif" || a.Duration != 3 {
				t.Fatalf("animation %#v", a)
			}
		}},
		{"document", `{"message_id":7,"date":1,"chat":{"id":2,"type":"private"},"document":{"file_id":"d1","file_unique_id":"du1","file_name":"report.pdf","mime_type":"application/pdf","file_size":2048}}`, KindDocument, func(t *testing.T, m *Message) {
			d := m.Document()
			if d == nil || string(d.Name) != "report.pdf" || d.Size != 2048 || m.File == nil {
				t.Fatalf("document %#v file %#v", d, m.File)
			}
		}},
		{"voice", `{"message_id":8,"date":1,"chat":{"id":2,"type":"private"},"voice":{"file_id":"v1","file_unique_id":"vu1","duration":7,"mime_type":"audio/ogg","file_size":900}}`, KindVoice, func(t *testing.T, m *Message) {
			if v := m.Voice(); v == nil || !v.Voice || v.Duration != 7 {
				t.Fatalf("voice %#v", v)
			}
		}},
		{"video-note", `{"message_id":9,"date":1,"chat":{"id":2,"type":"private"},"video_note":{"file_id":"n1","file_unique_id":"nu1","duration":11,"length":320,"mime_type":"video/mp4"}}`, KindVideoNote, func(t *testing.T, m *Message) {
			if n := m.VideoNote(); n == nil || !n.Round || n.Duration != 11 {
				t.Fatalf("video note %#v", n)
			}
		}},
		{"audio", `{"message_id":10,"date":1,"chat":{"id":2,"type":"private"},"audio":{"file_id":"au","file_unique_id":"auu","title":"Song","performer":"Artist","duration":42,"mime_type":"audio/mpeg"}}`, KindAudio, func(t *testing.T, m *Message) {
			if a := m.Audio(); a == nil || string(a.Title) != "Song" || string(a.Performer) != "Artist" || a.Duration != 42 {
				t.Fatalf("audio %#v", a)
			}
		}},
		{"photo", `{"message_id":11,"date":1,"chat":{"id":2,"type":"private"},"photo":[{"file_id":"p1","file_unique_id":"pu1","width":90,"height":60,"file_size":100},{"file_id":"p2","file_unique_id":"pu2","width":800,"height":533,"file_size":9000}]}`, KindPhoto, func(t *testing.T, m *Message) {
			p := m.Photo()
			if p == nil || len(p.Sizes) != 2 || p.Width != 800 || string(p.FileID) != "p2" {
				t.Fatalf("photo %#v", p)
			}
		}},
		{"video", `{"message_id":12,"date":1,"chat":{"id":2,"type":"private"},"video":{"file_id":"vid","file_unique_id":"vidu","width":1280,"height":720,"duration":15,"mime_type":"video/mp4","file_size":100000}}`, KindVideo, func(t *testing.T, m *Message) {
			if v := m.Video(); v == nil || v.Width != 1280 || v.Duration != 15 {
				t.Fatalf("video %#v", v)
			}
		}},
		{"poll", `{"message_id":13,"date":1,"chat":{"id":2,"type":"private"},"poll":{"id":"pl1","question":"Q?","options":[{"text":"A","voter_count":2},{"text":"B","voter_count":0}],"is_closed":false,"allows_multiple_answers":false,"total_voter_count":2}}`, KindPoll, func(t *testing.T, m *Message) {
			p := m.Poll()
			if p == nil || string(p.Question) != "Q?" || len(p.Answers) != 2 || p.Answers[0].Voters != 2 {
				t.Fatalf("poll %#v", p)
			}
		}},
		{"dice", `{"message_id":14,"date":1,"chat":{"id":2,"type":"private"},"dice":{"emoji":"🎲","value":5}}`, KindDice, func(t *testing.T, m *Message) {
			if d := m.Dice(); d == nil || d.Value != 5 || string(d.Emoticon) != "🎲" {
				t.Fatalf("dice %#v", d)
			}
		}},
		{"geo", `{"message_id":15,"date":1,"chat":{"id":2,"type":"private"},"location":{"latitude":55.75,"longitude":37.61,"live_period":600,"heading":90}}`, KindLocation, func(t *testing.T, m *Message) {
			l := m.Location()
			if l == nil || !l.Live || l.Latitude != 55.75 || l.Heading != 90 {
				t.Fatalf("location %#v", l)
			}
		}},
		{"venue", `{"message_id":16,"date":1,"chat":{"id":2,"type":"private"},"venue":{"location":{"latitude":1.5,"longitude":2.5},"title":"T","address":"A","provider":"g","venue_id":"v1","venue_type":"point"}}`, KindVenue, func(t *testing.T, m *Message) {
			v := m.Venue()
			if v == nil || string(v.Title) != "T" || v.Location.Latitude != 1.5 {
				t.Fatalf("venue %#v", v)
			}
		}},
		{"contact", `{"message_id":17,"date":1,"chat":{"id":2,"type":"private"},"contact":{"phone_number":"+100","first_name":"F","last_name":"L","user_id":55}}`, KindContact, func(t *testing.T, m *Message) {
			c := m.Contact()
			if c == nil || string(c.Phone) != "+100" || c.UserID != 55 {
				t.Fatalf("contact %#v", c)
			}
		}},
		{"forwarded", `{"message_id":18,"date":1,"chat":{"id":2,"type":"private"},"text":"fwd","forward_origin":{"type":"message_origin_user","date":5,"sender_user":{"id":77,"first_name":"S"},"author_signature":"sig"}}`, KindText, func(t *testing.T, m *Message) {
			f := m.Forward
			if f == nil || f.FromUser == nil || f.FromUser.ID != 77 || string(f.Signature) != "sig" {
				t.Fatalf("forward %#v", f)
			}
		}},
		{"reply-quote", `{"message_id":19,"date":1,"chat":{"id":2,"type":"private"},"text":"reply","reply_to_message":{"message_id":4,"date":1,"chat":{"id":2,"type":"private"},"text":"orig"},"quote":{"text":"part"}}`, KindText, func(t *testing.T, m *Message) {
			if m.Reply == nil || m.Reply.MessageID != 4 || string(m.Reply.Quote) != "part" {
				t.Fatalf("reply %#v", m.Reply)
			}
		}},
		{"spoiler-photo", `{"message_id":20,"date":1,"chat":{"id":2,"type":"private"},"photo":[{"file_id":"sp","file_unique_id":"spu","width":10,"height":10,"file_size":10}],"has_media_spoiler":true}`, KindPhoto, func(t *testing.T, m *Message) {
			if !m.HasSpoiler || m.Photo() == nil || !m.Photo().HasSpoiler {
				t.Fatalf("spoiler flags %#v", m)
			}
		}},
		{"album", `{"message_id":21,"date":1,"chat":{"id":2,"type":"private"},"photo":[{"file_id":"al1","file_unique_id":"alu1","width":10,"height":10,"file_size":5}],"media_group_id":"777"}`, KindPhoto, func(t *testing.T, m *Message) {
			if m.GroupedID != 777 {
				t.Fatalf("grouped %d", m.GroupedID)
			}
		}},
		{"service", `{"message_id":22,"date":1,"chat":{"id":2,"type":"private"},"new_chat_members":[{"id":3,"first_name":"N","is_bot":false}]}`, KindService, func(t *testing.T, m *Message) {
			if m.Kind != KindService {
				t.Fatalf("kind %s", m.Kind)
			}
		}},
		{"unknown", `{"message_id":23,"date":1,"chat":{"id":2,"type":"private"},"mystery_field":{"x":1}}`, KindUnknown, func(t *testing.T, m *Message) {
			if m.Kind != KindUnknown || !strings.Contains(string(m.Raw), "mystery_field") {
				t.Fatalf("unknown kind=%s raw=%s", m.Kind, m.Raw)
			}
		}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			message := decodeBot(t, test.message)
			if message == nil {
				t.Fatal("nil message")
			}
			if message.Kind != test.kind {
				t.Fatalf("kind = %s, want %s", message.Kind, test.kind)
			}
			test.check(t, message)
			if len(message.Raw) == 0 {
				t.Fatal("raw not preserved")
			}
		})
	}
}

func mtTextMessage(media any, extra map[string]any) tl.Dynamic {
	fields := map[string]any{
		"id":      int32(10),
		"peer_id": dvalue("peerUser", map[string]any{"user_id": int64(2)}),
		"date":    int32(1700000000),
		"message": "",
	}
	if media != nil {
		fields["media"] = media
	}
	for key, value := range extra {
		fields[key] = value
	}
	return dvalue("message", fields)
}

func documentMedia(mime string, flags map[string]any, attributes []any) any {
	fields := map[string]any{
		"flags": int32(0),
		"document": dvalue("document", map[string]any{
			"flags":          int32(0),
			"id":             int64(11),
			"access_hash":    int64(22),
			"file_reference": []byte{1, 2, 3},
			"date":           int32(1),
			"mime_type":      mime,
			"size":           int64(1000),
			"dc_id":          int32(2),
			"attributes":     attributes,
		}),
	}
	for key, value := range flags {
		fields[key] = value
	}
	return dvalue("messageMediaDocument", fields)
}

func photoMediaValue() any {
	return dvalue("messageMediaPhoto", map[string]any{
		"flags":   int32(1 << 3),
		"spoiler": true,
		"photo": dvalue("photo", map[string]any{
			"flags":          int32(0),
			"id":             int64(55),
			"access_hash":    int64(66),
			"file_reference": []byte{9},
			"date":           int32(1),
			"dc_id":          int32(2),
			"sizes": []any{
				dvalue("photoSize", map[string]any{"type": "s", "w": int32(90), "h": int32(60), "size": int32(100)}),
				dvalue("photoSize", map[string]any{"type": "y", "w": int32(800), "h": int32(533), "size": int32(9000)}),
				dvalue("photoStrippedSize", map[string]any{"type": "i", "bytes": []byte{1, 2}}),
			},
		}),
	})
}

func geoValue() any {
	return dvalue("geoPoint", map[string]any{"flags": int32(0), "long": 37.5, "lat": 55.5, "access_hash": int64(1)})
}

func pollValue() any {
	text := func(s string) any {
		return dvalue("textWithEntities", map[string]any{"text": s, "entities": []any{}})
	}
	return dvalue("poll", map[string]any{
		"id":              int64(7),
		"flags":           int32(1 << 2),
		"question":        text("Q?"),
		"multiple_choice": true,
		"answers": []any{
			dvalue("pollAnswer", map[string]any{"flags": int32(0), "text": text("A"), "option": []byte{0}}),
			dvalue("pollAnswer", map[string]any{"flags": int32(0), "text": text("B"), "option": []byte{1}}),
		},
		"hash": int64(0),
	})
}

func TestMTProtoMediaMatrix(t *testing.T) {
	stickerSet := dvalue("inputStickerSetEmpty", map[string]any{})
	cases := []struct {
		name  string
		media any
		extra map[string]any
		kind  MessageKind
		input string
		check func(*testing.T, *Message)
	}{
		{"text", nil, map[string]any{"message": "hello", "entities": []any{dvalue("messageEntityBold", map[string]any{"offset": int32(0), "length": int32(5)})}}, KindText, "", func(t *testing.T, m *Message) {
			if m.Text.String() != "hello" || len(m.Entities) != 1 || m.Entities[0].Type != "bold" {
				t.Fatalf("text %#v", m)
			}
		}},
		{"sticker-static", documentMedia("image/webp", map[string]any{}, []any{dvalue("documentAttributeSticker", map[string]any{"alt": "x", "stickerset": stickerSet})}), nil, KindSticker, "inputMediaDocument", func(t *testing.T, m *Message) {
			s := m.Sticker()
			if s == nil || string(s.StickerFormat) != "static" || s.ID != 11 {
				t.Fatalf("sticker %#v", s)
			}
		}},
		{"sticker-animated", documentMedia("application/x-tgsdocument", map[string]any{}, []any{dvalue("documentAttributeSticker", map[string]any{"alt": "a", "stickerset": stickerSet}), dvalue("documentAttributeAnimated", map[string]any{})}), nil, KindSticker, "inputMediaDocument", func(t *testing.T, m *Message) {
			if s := m.Sticker(); s == nil || string(s.StickerFormat) != "animated" {
				t.Fatalf("sticker %#v", s)
			}
		}},
		{"sticker-video", documentMedia("video/webm", map[string]any{}, []any{dvalue("documentAttributeSticker", map[string]any{"alt": "v", "stickerset": stickerSet}), dvalue("documentAttributeVideo", map[string]any{"duration": int32(2), "w": int32(512), "h": int32(512)})}), nil, KindSticker, "inputMediaDocument", func(t *testing.T, m *Message) {
			if s := m.Sticker(); s == nil || string(s.StickerFormat) != "video" || s.Width != 512 {
				t.Fatalf("sticker %#v", s)
			}
		}},
		{"gif", documentMedia("video/mp4", map[string]any{}, []any{dvalue("documentAttributeAnimated", map[string]any{}), dvalue("documentAttributeFilename", map[string]any{"file_name": "g.gif"})}), nil, KindAnimation, "inputMediaDocument", func(t *testing.T, m *Message) {
			if a := m.Animation(); a == nil || !a.Animated || string(a.Name) != "g.gif" {
				t.Fatalf("gif %#v", a)
			}
		}},
		{"document", documentMedia("application/pdf", map[string]any{}, []any{dvalue("documentAttributeFilename", map[string]any{"file_name": "doc.pdf"})}), nil, KindDocument, "inputMediaDocument", func(t *testing.T, m *Message) {
			if d := m.Document(); d == nil || string(d.Name) != "doc.pdf" {
				t.Fatalf("doc %#v", d)
			}
		}},
		{"voice", documentMedia("audio/ogg", map[string]any{"voice": true}, []any{dvalue("documentAttributeAudio", map[string]any{"duration": int32(6), "voice": true, "waveform": []byte{1, 2, 3}})}), nil, KindVoice, "inputMediaDocument", func(t *testing.T, m *Message) {
			v := m.Voice()
			if v == nil || !v.Voice || v.Duration != 6 || len(v.Waveform) != 3 {
				t.Fatalf("voice %#v", v)
			}
		}},
		{"video-note", documentMedia("video/mp4", map[string]any{"round": true}, []any{dvalue("documentAttributeVideo", map[string]any{"duration": int32(9), "w": int32(320), "h": int32(320), "round_message": true})}), nil, KindVideoNote, "inputMediaDocument", func(t *testing.T, m *Message) {
			if n := m.VideoNote(); n == nil || !n.Round || n.Duration != 9 {
				t.Fatalf("note %#v", n)
			}
		}},
		{"audio", documentMedia("audio/mpeg", map[string]any{}, []any{dvalue("documentAttributeAudio", map[string]any{"duration": int32(30), "title": "T", "performer": "P"})}), nil, KindAudio, "inputMediaDocument", func(t *testing.T, m *Message) {
			if a := m.Audio(); a == nil || a.Duration != 30 || string(a.Title) != "T" {
				t.Fatalf("audio %#v", a)
			}
		}},
		{"video", documentMedia("video/mp4", map[string]any{}, []any{dvalue("documentAttributeVideo", map[string]any{"duration": int32(12), "w": int32(640), "h": int32(360)})}), nil, KindVideo, "inputMediaDocument", func(t *testing.T, m *Message) {
			if v := m.Video(); v == nil || v.Width != 640 || v.Duration != 12 {
				t.Fatalf("video %#v", v)
			}
		}},
		{"photo", photoMediaValue(), nil, KindPhoto, "inputMediaPhoto", func(t *testing.T, m *Message) {
			p := m.Photo()
			if p == nil || p.ID != 55 || len(p.Sizes) != 3 || !p.HasSpoiler || p.Width != 800 {
				t.Fatalf("photo %#v", p)
			}
		}},
		{"poll", dvalue("messageMediaPoll", map[string]any{"flags": int32(0), "poll": pollValue(), "results": dvalue("pollResults", map[string]any{"flags": int32(0)})}), nil, KindPoll, "inputMediaPoll", func(t *testing.T, m *Message) {
			p := m.Poll()
			if p == nil || string(p.Question) != "Q?" || len(p.Answers) != 2 || !p.Multiple {
				t.Fatalf("poll %#v", p)
			}
		}},
		{"dice", dvalue("messageMediaDice", map[string]any{"flags": int32(0), "value": int32(4), "emoticon": "🎲"}), nil, KindDice, "inputMediaDice", func(t *testing.T, m *Message) {
			if d := m.Dice(); d == nil || d.Value != 4 {
				t.Fatalf("dice %#v", d)
			}
		}},
		{"geo", dvalue("messageMediaGeo", map[string]any{"geo": geoValue()}), nil, KindLocation, "inputMediaGeoPoint", func(t *testing.T, m *Message) {
			if l := m.Location(); l == nil || l.Latitude != 55.5 || l.Live {
				t.Fatalf("geo %#v", l)
			}
		}},
		{"geo-live", dvalue("messageMediaGeoLive", map[string]any{"flags": int32(0), "geo": geoValue(), "period": int32(600), "heading": int32(45)}), nil, KindLocation, "inputMediaGeoLive", func(t *testing.T, m *Message) {
			l := m.Location()
			if l == nil || !l.Live || l.Period != 600 || l.Heading != 45 {
				t.Fatalf("live %#v", l)
			}
		}},
		{"venue", dvalue("messageMediaVenue", map[string]any{"geo": geoValue(), "title": "Cafe", "address": "Main", "provider": "p", "venue_id": "v", "venue_type": "point"}), nil, KindVenue, "inputMediaVenue", func(t *testing.T, m *Message) {
			if v := m.Venue(); v == nil || string(v.Title) != "Cafe" {
				t.Fatalf("venue %#v", v)
			}
		}},
		{"contact", dvalue("messageMediaContact", map[string]any{"phone_number": "+1", "first_name": "F", "last_name": "L", "vcard": "", "user_id": int64(9)}), nil, KindContact, "inputMediaContact", func(t *testing.T, m *Message) {
			if c := m.Contact(); c == nil || c.UserID != 9 {
				t.Fatalf("contact %#v", c)
			}
		}},
		{"service", nil, map[string]any{"action": dvalue("messageActionChatCreate", map[string]any{"title": "T", "users": []any{int64(1)}})}, KindService, "", func(t *testing.T, m *Message) {
			if m.Kind != KindService || m.Media == nil || m.Media.Source.Name != "messageActionChatCreate" {
				t.Fatalf("service %#v", m)
			}
		}},
		{"unknown-media", dvalue("messageMediaGiveaway", map[string]any{"flags": int32(0), "channels": []any{}, "quantity": int32(1), "prize_description": "x", "until_date": int32(5)}), nil, KindUnknown, "", func(t *testing.T, m *Message) {
			if m.Kind != KindUnknown || m.Media == nil || m.Media.Source.Name != "messageMediaGiveaway" {
				t.Fatalf("unknown %#v", m)
			}
		}},
		{"reply-forward-group", nil, map[string]any{
			"message":    "x",
			"reply_to":   dvalue("messageReplyHeader", map[string]any{"flags": int32(1 << 4), "reply_to_msg_id": int32(3)}),
			"fwd_from":   dvalue("messageFwdHeader", map[string]any{"flags": int32(1 << 3), "date": int32(5), "post_author": "author"}),
			"grouped_id": int64(4242),
			"silent":     true,
		}, KindText, "", func(t *testing.T, m *Message) {
			if m.Reply == nil || m.Reply.MessageID != 3 || m.Forward == nil || string(m.Forward.Signature) != "author" || m.GroupedID != 4242 || !m.Silent {
				t.Fatalf("meta %#v", m)
			}
		}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			message := DecodeMTProtoMessageValue(mtTextMessage(test.media, test.extra))
			if message == nil {
				t.Fatal("nil message")
			}
			if message.Kind != test.kind {
				t.Fatalf("kind = %s, want %s", message.Kind, test.kind)
			}
			if test.check != nil {
				test.check(t, message)
			}
			if test.input != "" {
				media, err := InputMediaFromMessage(message)
				if err != nil {
					t.Fatalf("input media: %v", err)
				}
				if media.Name != test.input {
					t.Fatalf("input = %s, want %s", media.Name, test.input)
				}
			} else if message.IsMedia() {
				t.Fatal("expected input media")
			}
		})
	}
}

func TestBotEchoMatrix(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		mu.Lock()
		calls = append(calls, strings.TrimPrefix(request.URL.Path, "/bottoken/"))
		mu.Unlock()
		switch strings.TrimPrefix(request.URL.Path, "/bottoken/") {
		case "copyMessage":
			_, _ = writer.Write([]byte(`{"ok":true,"result":{"message_id":5}}`))
		case "forwardMessage":
			_, _ = writer.Write([]byte(`{"ok":true,"result":true}`))
		default:
			_, _ = writer.Write([]byte(`{"ok":true,"result":true}`))
		}
	}))
	defer server.Close()
	bot, err := botapi.New("token", botapi.WithBaseURL(server.URL), botapi.WithRetry(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	fixtures := []string{
		`{"message_id":1,"date":1,"chat":{"id":2,"type":"private"},"text":"t"}`,
		`{"message_id":2,"date":1,"chat":{"id":2,"type":"private"},"photo":[{"file_id":"p","file_unique_id":"pu","width":1,"height":1,"file_size":1}]}`,
		`{"message_id":3,"date":1,"chat":{"id":2,"type":"private"},"sticker":{"file_id":"s","file_unique_id":"su","type":"static","width":1,"height":1}}`,
		`{"message_id":4,"date":1,"chat":{"id":2,"type":"private"},"animation":{"file_id":"a","file_unique_id":"au","width":1,"height":1,"duration":1}}`,
		`{"message_id":5,"date":1,"chat":{"id":2,"type":"private"},"video":{"file_id":"v","file_unique_id":"vu","width":1,"height":1,"duration":1}}`,
		`{"message_id":6,"date":1,"chat":{"id":2,"type":"private"},"voice":{"file_id":"vo","file_unique_id":"vou","duration":1}}`,
		`{"message_id":7,"date":1,"chat":{"id":2,"type":"private"},"video_note":{"file_id":"vn","file_unique_id":"vnu","duration":1}}`,
		`{"message_id":8,"date":1,"chat":{"id":2,"type":"private"},"audio":{"file_id":"au2","file_unique_id":"auu2","duration":1}}`,
		`{"message_id":9,"date":1,"chat":{"id":2,"type":"private"},"document":{"file_id":"d","file_unique_id":"du","file_name":"f.bin"}}`,
		`{"message_id":10,"date":1,"chat":{"id":2,"type":"private"},"location":{"latitude":1.5,"longitude":2.5}}`,
		`{"message_id":11,"date":1,"chat":{"id":2,"type":"private"},"venue":{"location":{"latitude":1,"longitude":2},"title":"t","address":"a"}}`,
		`{"message_id":12,"date":1,"chat":{"id":2,"type":"private"},"contact":{"phone_number":"+1","first_name":"f"}}`,
		`{"message_id":13,"date":1,"chat":{"id":2,"type":"private"},"poll":{"id":"1","question":"q","options":[{"text":"a"}]}}`,
		`{"message_id":14,"date":1,"chat":{"id":2,"type":"private"},"dice":{"emoji":"🎲","value":1}}`,
	}
	ctx := context.Background()
	for _, fixture := range fixtures {
		message := decodeBot(t, fixture)
		if message == nil || !message.IsMedia() && message.Kind != KindText {
			t.Fatalf("fixture %s kind %v", fixture, message.Kind)
		}
		if _, err := bot.Call(ctx, "copyMessage", botapi.Params{"chat_id": message.Chat.ID, "from_chat_id": message.Chat.ID, "message_id": message.ID}); err != nil {
			t.Fatalf("kind %s copy: %v", message.Kind, err)
		}
		mu.Lock()
		ok := len(calls) > 0 && calls[len(calls)-1] == "copyMessage"
		mu.Unlock()
		if !ok {
			t.Fatalf("kind %s calls %v", message.Kind, calls)
		}
	}
}

func TestMTProtoEntityRoundTrip(t *testing.T) {
	entities := []Entity{
		{Type: "bold", Offset: 0, Length: 1},
		{Type: "strike", Offset: 1, Length: 1},
		{Type: "text_link", Offset: 2, Length: 3, URL: "https://x.io"},
		{Type: "text_mention", Offset: 5, Length: 1, User: &User{ID: 42}},
		{Type: "custom_emoji", Offset: 6, Length: 1, CustomEmojiID: "742"},
		{Type: "pre", Offset: 7, Length: 2, Language: "go"},
		{Type: "mystery", Offset: 9, Length: 1},
	}
	converted := entitiesToTL(entities)
	if converted == nil || len(*converted) != 6 {
		t.Fatalf("converted %#v", converted)
	}
	decoded := decodeMTProtoEntities(*converted)
	if len(decoded) != 6 {
		t.Fatalf("decoded %d", len(decoded))
	}
	if decoded[0].Type != "bold" || decoded[2].URL != "https://x.io" || decoded[3].User == nil || decoded[3].User.ID != 42 || decoded[4].CustomEmojiID != "742" || decoded[5].Language != "go" {
		t.Fatalf("decoded %#v", decoded)
	}
}

func TestSendMediaRequestFlags(t *testing.T) {
	message := DecodeMTProtoMessageValue(mtTextMessage(photoMediaValue(), map[string]any{"message": "cap"}))
	message.HasSpoiler = true
	media, err := InputMediaFromMessage(message)
	if err != nil {
		t.Fatal(err)
	}
	if media.Name != "inputMediaPhoto" {
		t.Fatalf("media %s", media.Name)
	}
	if flags, _ := media.Fields["flags"].(int32); flags&(1<<1) == 0 {
		t.Fatalf("spoiler flag missing: %#v", media.Fields)
	}
	if _, ok := media.Fields["id"].(any); !ok {
		t.Fatal("input photo missing")
	}
}

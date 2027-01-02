package runtime

import (
	"errors"
	"github.com/i-execute/GTG/entities"
	"math"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func TestSingleMediaNeverSendsMalformedReplyOrCaption(t *testing.T) {
	peer := tl.Dynamic{Name: "inputPeerSelf"}
	media := tl.Dynamic{Name: "inputMediaDice", Fields: map[string]any{"emoticon": "🎲"}}
	tests := map[string]Message{
		"overflow reply":  {Reply: &ReplyInfo{MessageID: math.MaxInt32 + 4}},
		"negative reply":  {Reply: &ReplyInfo{MessageID: -1}},
		"half surrogate":  {Caption: telegramText("A😀"), CaptionEntities: []Entity{{Type: "bold", Offset: 2, Length: 1}}},
		"unknown type":    {Caption: telegramText("A"), CaptionEntities: []Entity{{Type: "unsupported", Offset: 0, Length: 1}}},
		"unresolved user": {Caption: telegramText("A"), CaptionEntities: []Entity{{Type: "text_mention", Offset: 0, Length: 1, User: &User{ID: 33}}}},
	}
	for n, m := range tests {
		t.Run(n, func(t *testing.T) {
			if r := SendMediaRequest(peer, &m, media, 11); r.Name != "" {
				t.Fatalf("invalid input emitted %s: %v", r.Name, r.Fields)
			}
		})
	}
	if r := SendMediaRequest(peer, nil, media, 0); r.Name != "" {
		t.Fatalf("zero random_id emitted: %s", r.Name)
	}
}

func TestMediaCaptionsUseResolvedInputUserOnWire(t *testing.T) {
	cache := entities.New()
	cache.Put(entities.Entity{Kind: entities.User, ID: 33, AccessHash: 77})
	p := tl.Dynamic{Name: "inputPeerSelf"}
	m := Message{Kind: KindPhoto, Media: &Media{Photo: &PhotoMedia{ID: 91, AccessHash: 92, FileReference: []byte{2}}}, Caption: telegramText("A😀"), CaptionEntities: []Entity{{Type: "text_mention", Offset: 1, Length: 2, User: &User{ID: 33}}}, Silent: true, Reply: &ReplyInfo{MessageID: 9, Quote: telegramText("quote")}}
	media, e := InputMediaFromMessage(&m)
	if e != nil {
		t.Fatal(e)
	}
	solo, e := BuildSendMediaRequestWithCache(p, &m, media, -5, cache)
	if e != nil {
		t.Fatal(e)
	}
	album, e := BuildMultiMediaRequestWithCache(p, []Message{m, m}, []int64{-5, 2}, cache)
	if e != nil {
		t.Fatal(e)
	}
	for _, request := range []tl.Dynamic{solo, album} {
		w := retainedWire(t, request)
		reply := w.Fields["reply_to"].(tl.Dynamic)
		if w.Fields["silent"] != true || reply.Fields["reply_to_msg_id"] != int32(9) || reply.Fields["quote_text"] != "quote" {
			t.Fatal(w)
		}
		item := w
		if multi, ok := w.Fields["multi_media"].([]any); ok {
			item = multi[0].(tl.Dynamic)
		}
		ent := item.Fields["entities"].([]any)[0].(tl.Dynamic)
		user := ent.Fields["user_id"].(tl.Dynamic)
		if item.Fields["random_id"] != int64(-5) || item.Fields["message"] != "A😀" || ent.Name != "inputMessageEntityMentionName" || ent.Fields["offset"] != int32(1) || user.Name != "inputUser" || user.Fields["user_id"] != int64(33) || user.Fields["access_hash"] != int64(77) {
			t.Fatal(w)
		}
	}
	if _, e = BuildSendMediaRequest(p, &m, media, 10); !errors.Is(e, ErrFormat) {
		t.Fatal(e)
	}
}

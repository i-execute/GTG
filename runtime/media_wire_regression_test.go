package runtime

import (
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"math"
	"testing"
)

func TestRefreshMessageUsesInputMessageID(t *testing.T) {
	r := GetMessagesRequest(17)
	wire, err := schema.Builtin().Encode(r)
	if err != nil {
		t.Fatalf("cannot encode real request: %v", err)
	}
	decoded, _, err := schema.Builtin().Decode(wire)
	if err != nil {
		t.Fatal(err)
	}
	items := decoded.Fields["id"].([]any)
	id := items[0].(tl.Dynamic)
	if id.Name != "inputMessageID" || id.Fields["id"] != int32(17) {
		t.Fatal(id)
	}
	for _, bad := range []int64{-1, 0, math.MaxInt32 + 1} {
		if GetMessagesRequest(bad).Name != "" {
			t.Fatalf("truncated id %d", bad)
		}
	}
}
func TestAlbumInvalidDoesNotPanicOrLoseItems(t *testing.T) {
	peer := tl.Dynamic{Name: "inputPeerSelf"}
	m := Message{Kind: KindPhoto, Media: &Media{Photo: &PhotoMedia{ID: 91, AccessHash: 92, FileReference: []byte{2}}}}
	for _, tc := range []struct {
		m   []Message
		ids []int64
	}{{[]Message{m, m}, []int64{3}}, {[]Message{m, {}}, []int64{2, 3}}, {[]Message{m, m}, []int64{3, 3}}, {[]Message{m}, []int64{2}}} {
		if r := SendMultiMediaRequest(peer, tc.m, tc.ids); r.Name != "" {
			t.Fatalf("built partial/invalid album: %#v", r)
		}
	}
}
func TestCheckedAlbumAndChannelRefreshRoundTrip(t *testing.T) {
	peer := tl.Dynamic{Name: "inputPeerSelf"}
	first := Message{Kind: KindPhoto, Media: &Media{Photo: &PhotoMedia{ID: 91, AccessHash: 92, FileReference: []byte{2}}}, Caption: telegramText("A😀"), CaptionEntities: []Entity{{Type: "bold", Offset: 1, Length: 2}}, Silent: true, Reply: &ReplyInfo{MessageID: 9}}
	second := first
	second.Caption = nil
	second.CaptionEntities = nil
	second.Reply = nil
	req, err := BuildMultiMediaRequest(peer, []Message{first, second}, []int64{501, 502})
	if err != nil {
		t.Fatal(err)
	}
	wire, e := schema.Builtin().Encode(req)
	if e != nil {
		t.Fatal(e)
	}
	album, _, e := schema.Builtin().Decode(wire)
	if e != nil {
		t.Fatal(e)
	}
	items := album.Fields["multi_media"].([]any)
	item := items[0].(tl.Dynamic)
	if len(items) != 2 || album.Fields["silent"] != true || album.Fields["reply_to"].(tl.Dynamic).Fields["reply_to_msg_id"] != int32(9) || item.Fields["message"] != "A😀" || len(item.Fields["entities"].([]any)) != 1 || items[1].(tl.Dynamic).Fields["random_id"] != int64(502) {
		t.Fatal(album)
	}
	bad := first
	bad.CaptionEntities = []Entity{{Type: "bold", Offset: 2, Length: 1}}
	if _, e := BuildMultiMediaRequest(peer, []Message{bad, second}, []int64{3, 5}); e == nil {
		t.Fatal("split UTF16 accepted")
	}
	channel := tl.Dynamic{Name: "inputChannel", Fields: map[string]any{"channel_id": int64(111), "access_hash": int64(222)}}
	r, e := GetChannelMessagesRequest(channel, 17)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = schema.Builtin().Encode(r); e != nil || r.Name != "channels.getMessages" {
		t.Fatal(e, r)
	}
}

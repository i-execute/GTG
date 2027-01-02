package runtime

import (
	"errors"
	"testing"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func activePhoto() Message {
	return Message{Kind: KindPhoto, Media: &Media{Photo: &PhotoMedia{ID: 99, AccessHash: 77, FileReference: []byte{2}}}, Caption: telegramText("archive"), CaptionAboveMedia: true}
}

func TestActiveSendRequestRejectsDroppedCaptionPolicy(t *testing.T) {
	msg := activePhoto()
	active := shiftedMediaSchema(t, "messages.sendMedia", map[string]int{"invert_media": -1})
	peer := tl.Dynamic{Name: "inputPeerSelf"}
	req, err := BuildSendMediaRequestWithSchema(peer, &msg, 11, nil, active)
	if !errors.Is(err, ErrInputMedia) {
		b, e := active.Encode(req)
		if e != nil {
			t.Fatal(e)
		}
		w, _, e := active.Decode(b)
		if e != nil {
			t.Fatal(e)
		}
		t.Fatalf("successfully built request that loses above-media placement: %v", w.Fields["invert_media"])
	}
}

func TestActiveSendRequestUsesOnlyNewFlagPosition(t *testing.T) {
	msg := activePhoto()
	active := shiftedMediaSchema(t, "messages.sendMedia", map[string]int{"invert_media": 30})
	peer := tl.Dynamic{Name: "inputPeerSelf"}
	req, err := BuildSendMediaRequestWithSchema(peer, &msg, 11, nil, active)
	if err != nil {
		t.Fatal(err)
	}
	b, e := active.Encode(req)
	if e != nil {
		t.Fatal(e)
	}
	w, _, e := active.Decode(b)
	if e != nil {
		t.Fatal(e)
	}
	if w.Fields["flags"] != int32(1<<30) {
		t.Fatalf("expected only active bit 30, got %#x", w.Fields["flags"])
	}
}

func TestCheckedSendNeverDropsNestedMeaning(t *testing.T) {
	msg := activePhoto()
	msg.Chat.ID = 0
	msg.Reply = &ReplyInfo{MessageID: 4, ChecklistTaskID: 7}
	msg.CaptionEntities = []Entity{{Type: "expandable_blockquote", Offset: 0, Length: 7}}
	peer := tl.Dynamic{Name: "inputPeerSelf"}
	for _, tc := range []struct {
		name, field string
		albumOnly   bool
	}{
		{"inputReplyToMessage", "todo_item_id", false},
		{"messageEntityBlockquote", "collapsed", false},
		{"inputSingleMedia", "entities", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active := shiftedMediaSchema(t, tc.name, map[string]int{tc.field: -1})
			if !tc.albumOnly {
				if _, e := BuildSendMediaRequestWithSchema(peer, &msg, 1, nil, active); !errors.Is(e, ErrInputMedia) {
					t.Fatal(e)
				}
			}
			if _, e := BuildMultiMediaRequestWithSchema(peer, []Message{msg, msg}, []int64{1, 2}, nil, active); !errors.Is(e, ErrInputMedia) {
				t.Fatal(e)
			}
		})
	}
}
func TestCheckedAlbumUsesOneSchemaForEveryItemAndEnvelope(t *testing.T) {
	msg := activePhoto()
	msg.CaptionEntities = []Entity{{Type: "bold", Offset: 0, Length: 7}}
	msg.Media.Source = tl.Dynamic{Name: "messageMediaPhoto", Fields: map[string]any{"ttl_seconds": int32(13)}}
	peer := tl.Dynamic{Name: "inputPeerSelf"}
	type where struct {
		name, field string
		bit         int
	}
	moves := []where{{"inputSingleMedia", "entities", 24}, {"messages.sendMultiMedia", "invert_media", 27}, {"inputMediaPhoto", "ttl_seconds", 29}}
	for _, mv := range moves {
		t.Run(mv.name, func(t *testing.T) {
			active := shiftedMediaSchema(t, mv.name, map[string]int{mv.field: mv.bit})
			req, e := BuildMultiMediaRequestWithSchema(peer, []Message{msg, msg}, []int64{4, 5}, nil, active)
			if e != nil {
				t.Fatal(e)
			}
			wire, e := active.Encode(req)
			if e != nil {
				t.Fatal(e)
			}
			w, u, e := active.Decode(wire)
			if e != nil || u != nil {
				t.Fatal(e, u)
			}
			for _, x := range w.Fields["multi_media"].([]any) {
				item := x.(tl.Dynamic)
				media := item.Fields["media"].(tl.Dynamic)
				byName := map[string]tl.Dynamic{w.Name: w, item.Name: item, media.Name: media}
				if byName[mv.name].Fields["flags"] != int32(1<<mv.bit) {
					t.Fatal(mv, byName[mv.name])
				}
				if media.Fields["ttl_seconds"] != int32(13) || w.Fields["invert_media"] != true || len(item.Fields["entities"].([]any)) != 1 {
					t.Fatal(w)
				}
			}
		})
	}
}

func TestCheckedQuizUsesActiveOptionEncoding(t *testing.T) {
	ds := schema.Builtin().Declarations()
	for i, d := range ds {
		if d.Name == "inputMediaPoll" {
			for j, f := range d.Fields {
				if f.Name == "correct_answers" {
					ds[i].Fields[j].Type = "flags.0?Vector<bytes>"
				}
			}
		}
	}
	active, e := tl.Build(ds)
	if e != nil {
		t.Fatal(e)
	}
	m := quizWireMessage(t, true)
	req, e := BuildSendMediaRequestWithSchema(tl.Dynamic{Name: "inputPeerSelf"}, m, 6, nil, active)
	if e != nil {
		t.Fatal(e)
	}
	wire, e := active.Encode(req)
	if e != nil {
		t.Fatal(e)
	}
	w, u, e := active.Decode(wire)
	if e != nil || u != nil {
		t.Fatal(e, u)
	}
	keys := w.Fields["media"].(tl.Dynamic).Fields["correct_answers"].([]any)
	if len(keys) != 2 || string(keys[0].([]byte)) != "0" || string(keys[1].([]byte)) != "2" {
		t.Fatal(keys)
	}
}

func TestCheckedMediaOwnsFileReferencesAfterBuild(t *testing.T) {
	msg := activePhoto()
	active := schema.Builtin()
	peer := tl.Dynamic{Name: "inputPeerSelf"}
	msgs := []Message{msg, msg}
	req, e := BuildSendMediaRequestWithSchema(peer, &msg, 1, nil, active)
	if e != nil {
		t.Fatal(e)
	}
	alb, e := BuildMultiMediaRequestWithSchema(peer, msgs, []int64{1, 2}, nil, active)
	if e != nil {
		t.Fatal(e)
	}
	first, e := active.Encode(req)
	if e != nil {
		t.Fatal(e)
	}
	second, e := active.Encode(alb)
	if e != nil {
		t.Fatal(e)
	}
	msg.Media.Photo.FileReference[0]++
	for i, q := range []tl.Dynamic{req, alb} {
		wire, e := active.Encode(q)
		if e != nil || string(wire) != string([][]byte{first, second}[i]) {
			t.Fatalf("checked request %d retained mutable caller file reference", i)
		}
	}
}

package runtime

import (
	"errors"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func TestBotPollInputKeepsEligibilityAndFormatting(t *testing.T) {
	m := decodeBot(t, `{"message_id":1,"chat":{"id":2},"poll":{"id":"3","type":"quiz","question":"Q😀","question_entities":[{"offset":1,"length":2,"type":"custom_emoji","custom_emoji_id":"123"}],"members_only":true,"allows_revoting":false,"country_codes":["DE","BR"],"options":[{"text":"A","text_entities":[{"type":"italic","offset":0,"length":1}]},{"text":"B"}],"correct_option_ids":[0],"explanation":"B 😀","explanation_entities":[{"type":"bold","offset":2,"length":2}],"media":{"location":{"latitude":51,"longitude":4}}}}`)
	converted, err := InputMediaFromMessage(m)
	if err != nil {
		t.Fatal(err)
	}
	raw := retainedWire(t, converted)
	p := raw.Fields["poll"].(tl.Dynamic)
	if p.Fields["subscribers_only"] != true || p.Fields["revoting_disabled"] != true {
		t.Fatalf("voting policy: %+v", p.Fields)
	}
	countries, _ := p.Fields["countries_iso2"].([]any)
	if len(countries) != 2 || countries[0] != "DE" || countries[1] != "BR" {
		t.Fatal(countries)
	}
	format := func(obj any, want string) {
		t.Helper()
		x := obj.(tl.Dynamic)
		v := dynamicList(x.Fields["entities"])
		if len(v) != 1 || v[0].Name != want {
			t.Fatalf("%v", x)
		}
	}
	format(p.Fields["question"], "messageEntityCustomEmoji")
	format(dynamicList(p.Fields["answers"])[0].Fields["text"], "messageEntityItalic")
	if raw.Fields["solution"] != "B 😀" || len(dynamicList(raw.Fields["solution_entities"])) != 1 || raw.Fields["attached_media"].(tl.Dynamic).Name != "inputMediaGeoPoint" {
		t.Fatal(raw)
	}
}

func TestBotPollInputsRefuseUnresolvedFileAttachments(t *testing.T) {
	for _, raw := range []string{
		`{"question":"Q","options":[{"text":"a"},{"text":"b"}],"media":{"photo":[{"file_id":"bot-only","width":1,"height":1}]}}`,
		`{"question":"Q","options":[{"text":"a","media":{"video":{"file_id":"bot-only"}}},{"text":"b"}]}`,
		`{"question":"Q","options":[{"text":"a"},{"text":"b"}],"country_codes":["???"]}`,
	} {
		m := decodeBot(t, `{"message_id":1,"chat":{"id":2},"poll":`+raw+`}`)
		if _, err := InputMediaFromMessage(m); !errors.Is(err, ErrInputMedia) {
			t.Fatal(err)
		}
	}
}

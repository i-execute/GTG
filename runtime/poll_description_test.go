package runtime

import (
	"errors"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func TestBotPollDescriptionIsNativeMessageCaptionNotQuizSolution(t *testing.T) {
	m := decodeBot(t, `{"message_id":19,"date":2,"chat":{"id":7,"type":"private"},"poll":{"type":"quiz","question":"Which?","id":"7","options":[{"text":"a"},{"text":"b"}],"correct_option_ids":[0],"description":"Read 😀","description_entities":[{"type":"italic","offset":5,"length":2}],"explanation":"Different","explanation_entities":[{"type":"bold","offset":0,"length":9}]}}`)
	media, err := InputMediaFromMessage(m)
	if err != nil {
		t.Fatal(err)
	}
	dst := retainedValue(t, "inputPeerSelf", nil)
	req, err := BuildSendMediaRequest(dst, m, media, 110)
	if err != nil {
		t.Fatal(err)
	}
	got := retainedWire(t, req)
	desc := dynamicList(got.Fields["entities"])
	sol := got.Fields["media"].(tl.Dynamic)
	if got.Fields["message"] != "Read 😀" || len(desc) != 1 || desc[0].Name != "messageEntityItalic" || desc[0].Fields["offset"] != int32(5) || desc[0].Fields["length"] != int32(2) || sol.Fields["solution"] != "Different" || dynamicList(sol.Fields["solution_entities"])[0].Name != "messageEntityBold" {
		t.Fatalf("caption=%v spans=%+v solution=%+v", got.Fields["message"], desc, sol)
	}
}

func TestEditedBotPollTextKeepsSpansOnCurrentText(t *testing.T) {
	m := decodeBot(t, `{"message_id":2,"date":2,"chat":{"id":7,"type":"private"},"poll":{"type":"regular","question":"one","question_entities":[{"type":"bold","offset":0,"length":3}],"options":[{"text":"red","text_entities":[{"type":"italic","offset":0,"length":3}]},{"text":"two"}]}}`)
	p := m.Poll()
	p.Question = Bytes("two")
	p.Answers[0].Text = Bytes("new")
	in, e := InputMediaFromMessage(m)
	if e != nil {
		t.Fatal(e)
	}
	out := retainedWire(t, in).Fields["poll"].(tl.Dynamic)
	q := out.Fields["question"].(tl.Dynamic)
	a := dynamicList(out.Fields["answers"])[0].Fields["text"].(tl.Dynamic)
	if q.Fields["text"] != "two" || a.Fields["text"] != "new" || len(dynamicList(q.Fields["entities"])) != 1 || len(dynamicList(a.Fields["entities"])) != 1 {
		t.Fatal(out)
	}
	p.Answers[0].Text = Bytes("x")
	if _, e = InputMediaFromMessage(m); !errors.Is(e, ErrInputMedia) {
		t.Fatal(e)
	}
}

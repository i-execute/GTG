package runtime

import (
	"errors"
	"testing"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func quizWireMessage(t *testing.T, keys bool) *Message {
	if !keys {
		return decodeBot(t, `{"message_id":19,"chat":{"id":2},"poll":{"type":"quiz","question":"q","is_anonymous":true,"options":[{"text":"a"},{"text":"b"}]}}`)
	}
	return decodeBot(t, `{"message_id":19,"chat":{"id":2},"poll":{"type":"quiz","question":"q","is_anonymous":true,"allows_multiple_answers":true,"open_period":45,"options":[{"text":"a"},{"text":"b"},{"text":"c"}],"correct_option_ids":[0,2]}}`)
}

func TestQuizInputWireNeverBecomesRegularOrPublic(t *testing.T) {
	msg := quizWireMessage(t, true)
	req, e := InputMediaFromMessage(msg)
	if e != nil {
		t.Fatal(e)
	}
	w := retainedWire(t, req)
	p := w.Fields["poll"].(tl.Dynamic)
	if p.Fields["quiz"] != true || p.Fields["multiple_choice"] != true || p.Fields["public_voters"] == true || p.Fields["close_period"] != int32(45) {
		t.Errorf("different poll semantics: %#v", p.Fields)
	}
	a, ok := w.Fields["correct_answers"].([]any)
	if !ok || len(a) != 2 || a[0] != int32(0) || a[1] != int32(2) {
		t.Errorf("incorrect answer keys %#v", w.Fields["correct_answers"])
	}
	if _, e := InputMediaFromMessage(quizWireMessage(t, false)); !errors.Is(e, ErrInputMedia) {
		t.Fatal("unavailable correct answer accepted:", e)
	}
}

func TestQuizLegacyCorrectAnswerVectorUsesCompiledFieldType(t *testing.T) {
	ds := schema.Builtin().Declarations()
	for i := range ds {
		if ds[i].Name == "inputMediaPoll" {
			for j := range ds[i].Fields {
				if ds[i].Fields[j].Name == "correct_answers" {
					ds[i].Fields[j].Type = "flags.0?Vector<bytes>"
				}
			}
		}
	}
	old, e := tl.Build(ds)
	if e != nil {
		t.Fatal(e)
	}
	req, e := InputMediaFromMessageWithSchema(quizWireMessage(t, true), old)
	if e != nil {
		t.Fatal(e)
	}
	b, e := old.Encode(req)
	if e != nil {
		t.Fatal(e)
	}
	w, u, e := old.Decode(b)
	if e != nil || u != nil {
		t.Fatal(u, e)
	}
	a := w.Fields["correct_answers"].([]any)
	opts := dynamicList(w.Fields["poll"].(tl.Dynamic).Fields["answers"])
	if len(a) != 2 || string(a[0].([]byte)) != string(opts[0].Fields["option"].([]byte)) || string(a[1].([]byte)) != string(opts[2].Fields["option"].([]byte)) {
		t.Fatal(a)
	}
}

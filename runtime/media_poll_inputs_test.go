package runtime

import (
	"errors"
	"testing"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func TestRichPollNeverDropsUnsupportedAttachmentOrSolution(t *testing.T) {
	for _, n := range []string{"attached_media", "solution_media", "answer_media", "solution"} {
		t.Run(n, func(t *testing.T) {
			p := pollValue().(tl.Dynamic)
			res := retainedValue(t, "pollResults", nil)
			body := map[string]any{"poll": p, "results": res}
			missing := tl.Dynamic{Name: "messageMediaUnsupported"}
			switch n {
			case "attached_media":
				body[n] = missing
			case "solution_media":
				res.Fields[n] = missing
			case "answer_media":
				p.Fields["answers"].([]any)[0].(tl.Dynamic).Fields["media"] = missing
			case "solution":
				res.Fields[n] = "A"
				res.Fields["solution_entities"] = []any{tl.Dynamic{Name: "messageEntityBold", Fields: map[string]any{"offset": int32(2), "length": int32(1)}}}
			}
			m := retainedMessage(t, retainedValue(t, "messageMediaPoll", body), false)
			if _, err := InputMediaFromMessage(m); !errors.Is(err, ErrInputMedia) {
				t.Fatalf("%s returned %v", n, err)
			}
		})
	}
}

func TestRichPollRefusesUnsupportedActiveSchema(t *testing.T) {
	ds := schema.Builtin().Declarations()
	for i := range ds {
		if ds[i].Name == "inputMediaPoll" {
			tags := ds[i].Fields[:0:0]
			for _, x := range ds[i].Fields {
				if x.Name != "attached_media" {
					tags = append(tags, x)
				}
			}
			ds[i].Fields = tags
		}
	}
	active, err := tl.Build(ds)
	if err != nil {
		t.Fatal(err)
	}
	m := retainedMessage(t, retainedValue(t, "messageMediaPoll", map[string]any{"poll": pollValue(), "results": retainedValue(t, "pollResults", nil), "attached_media": retainedValue(t, "messageMediaGeo", map[string]any{"geo": geoValue()})}), false)
	if _, err := InputMediaFromMessageWithSchema(m, active); !errors.Is(err, ErrInputMedia) {
		t.Fatal(err)
	}
}

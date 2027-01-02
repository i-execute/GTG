package runtime

import (
	"bytes"
	"encoding/json"

	"github.com/i-execute/GTG/tl"
)

func botPollEntities(text string, data []byte, name string) ([]any, error) {
	raw, present := objectField(data, name)
	if !present {
		return []any{}, nil
	}
	ents := decodeBotEntitiesValue(raw)
	if len(raw) == 0 || raw[0] != '[' || len(ents) != len(scanArray(raw)) {
		return nil, ErrInputMedia
	}
	xs, e := (FormattedText{Text: text, Entities: ents}).MTProtoEntities()
	if e != nil {
		return nil, ErrInputMedia
	}
	out := make([]any, len(xs))
	for i := range xs {
		out[i] = xs[i]
	}
	return out, nil
}

func botPollAttachment(raw []byte, active *tl.Schema) (tl.Dynamic, error) {
	m := &Message{Raw: raw}
	if !decodeBotMedia(m, raw) || (m.Kind != KindLocation && m.Kind != KindVenue) {
		return tl.Dynamic{}, ErrInputMedia
	}
	return InputMediaFromMessageWithSchema(m, active)
}

func botPollText(text string, data []byte, entitiesKey string) (tl.Dynamic, error) {
	ents, e := botPollEntities(text, data, entitiesKey)
	if e != nil {
		return tl.Dynamic{}, e
	}
	return tl.Dynamic{Name: "textWithEntities", Fields: map[string]any{"text": text, "entities": ents}}, nil
}

func fillBotPoll(poll *PollMedia, converted tl.Dynamic, fields map[string]any, active *tl.Schema) error {
	if len(poll.Raw) == 0 {
		return nil
	}
	policy := []struct {
		json, tl string
		inverted bool
	}{{"members_only", "subscribers_only", false}, {"allows_revoting", "revoting_disabled", true}}
	for _, f := range policy {
		if v, present := objectField(poll.Raw, f.json); present {
			if !bytes.Equal(v, []byte("true")) && !bytes.Equal(v, []byte("false")) {
				return ErrInputMedia
			}
			if bytes.Equal(v, []byte("true")) == f.inverted {
				continue
			}
			if !hasTLField(active, "poll", f.tl) {
				return ErrInputMedia
			}
			converted.Fields[f.tl] = true
		}
	}
	if raw, present := objectField(poll.Raw, "country_codes"); present {
		var countries []string
		if e := json.Unmarshal(raw, &countries); e != nil || countries == nil {
			return ErrInputMedia
		}
		if len(countries) > 0 {
			if !hasTLField(active, "poll", "countries_iso2") {
				return ErrInputMedia
			}
			items := make([]any, len(countries))
			for i, s := range countries {
				if len(s) != 2 || s[0] < 'A' || s[0] > 'Z' || s[1] < 'A' || s[1] > 'Z' {
					return ErrInputMedia
				}
				items[i] = s
			}
			converted.Fields["countries_iso2"] = items
		}
	}
	q, e := botPollText(poll.Question.String(), poll.Raw, "question_entities")
	if e != nil {
		return e
	}
	converted.Fields["question"] = q
	opts := converted.Fields["answers"].([]any)
	for i, a := range poll.Answers {
		if len(a.Raw) == 0 {
			continue
		}
		txt, e := botPollText(a.Text.String(), a.Raw, "text_entities")
		if e != nil {
			return e
		}
		opt := opts[i].(tl.Dynamic)
		opt.Fields["text"] = txt
		if raw, present := objectField(a.Raw, "media"); present {
			if !hasTLField(active, "inputPollAnswer", "media") {
				return ErrInputMedia
			}
			media, e := botPollAttachment(raw, active)
			if e != nil {
				return e
			}
			opts[i] = tl.Dynamic{Name: "inputPollAnswer", Fields: map[string]any{"text": txt, "media": media}}
		}
	}
	for _, f := range []struct{ json, tl string }{{"media", "attached_media"}, {"explanation_media", "solution_media"}} {
		if raw, present := objectField(poll.Raw, f.json); present {
			if !hasTLField(active, "inputMediaPoll", f.tl) {
				return ErrInputMedia
			}
			media, e := botPollAttachment(raw, active)
			if e != nil {
				return e
			}
			fields[f.tl] = media
		}
	}
	if _, present := objectField(poll.Raw, "explanation"); present {
		if !hasTLField(active, "inputMediaPoll", "solution") || !hasTLField(active, "inputMediaPoll", "solution_entities") {
			return ErrInputMedia
		}
		ex, e := botPollText(stringField(poll.Raw, "explanation").String(), poll.Raw, "explanation_entities")
		if e != nil {
			return e
		}
		fields["solution"], fields["solution_entities"] = ex.Fields["text"], ex.Fields["entities"]
	}
	return nil
}

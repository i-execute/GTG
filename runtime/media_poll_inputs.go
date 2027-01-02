package runtime

import "github.com/i-execute/GTG/tl"

func hasTLField(active *tl.Schema, constructor, name string) bool {
	d, ok := active.Declaration(constructor)
	if !ok {
		return false
	}
	for _, field := range d.Fields {
		if field.Name == name {
			return true
		}
	}
	return false
}

func inputPollAttachment(raw any, active *tl.Schema) (tl.Dynamic, error) {
	media, ok := raw.(tl.Dynamic)
	if !ok || media.Name == "messageMediaPoll" {
		return tl.Dynamic{}, ErrInputMedia
	}
	var m Message
	decodeMTProtoMedia(&m, media)
	return InputMediaFromMessageWithSchema(&m, active)
}

func fillPollAttachments(poll *PollMedia, converted tl.Dynamic, fields map[string]any, active *tl.Schema) error {
	if poll.Source.Name != "messageMediaPoll" {
		return fillBotPoll(poll, converted, fields, active)
	}
	list := dynamicList(converted.Fields["answers"])
	for i, item := range list {
		raw, has := item.Fields["media"]
		_, attributed := item.Fields["added_by"]
		if !has && !attributed {
			continue
		}
		if !hasTLField(active, "inputPollAnswer", "text") {
			return ErrInputMedia
		}
		f := map[string]any{"text": item.Fields["text"]}
		if has {
			if !hasTLField(active, "inputPollAnswer", "media") {
				return ErrInputMedia
			}
			m, err := inputPollAttachment(raw, active)
			if err != nil {
				return err
			}
			f["media"] = m
		}
		list[i] = tl.Dynamic{Name: "inputPollAnswer", Fields: f}
	}
	out := make([]any, len(list))
	for i := range list {
		out[i] = list[i]
	}
	converted.Fields["answers"] = out
	results, _ := poll.Source.Fields["results"].(tl.Dynamic)
	for _, f := range []struct {
		values map[string]any
		key    string
	}{{poll.Source.Fields, "attached_media"}, {results.Fields, "solution_media"}} {
		if raw, has := f.values[f.key]; has {
			if !hasTLField(active, "inputMediaPoll", f.key) {
				return ErrInputMedia
			}
			m, err := inputPollAttachment(raw, active)
			if err != nil {
				return err
			}
			fields[f.key] = m
		}
	}
	if raw, present := results.Fields["solution"]; present {
		text, ok := raw.(string)
		if !ok || !hasTLField(active, "inputMediaPoll", "solution") || !hasTLField(active, "inputMediaPoll", "solution_entities") {
			return ErrInputMedia
		}
		ents := dynamicList(results.Fields["solution_entities"])
		if ok := (FormattedText{Text: text, Entities: decodeMTProtoEntities(ents)}).validEntityRanges(); !ok {
			return ErrInputMedia
		}
		for _, x := range ents {
			if x.Name == "messageEntityMentionName" {
				return ErrInputMedia
			}
		}
		fields["solution"] = text
		out := make([]any, len(ents))
		g := make(eventGraph)
		for i := range ents {
			out[i] = g.copy(ents[i])
		}
		fields["solution_entities"] = out
	}
	return nil
}

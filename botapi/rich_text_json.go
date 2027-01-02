package botapi

import (
	"bytes"
	"encoding/json"
)

type RichTextString string
type RichTextSequence []RichText

func (RichTextString) richText()   {}
func (RichTextSequence) richText() {}

func DecodeRichTextJSON(data json.RawMessage) (RichText, error) {
	raw := bytes.TrimSpace(data)
	if len(raw) == 0 {
		return nil, ErrResponse
	}
	if !boundedUnion(raw) {
		return nil, errUnionDepth
	}
	switch raw[0] {
	case '"':
		var s string
		if e := json.Unmarshal(raw, &s); e != nil {
			return nil, e
		}
		return RichTextString(s), nil
	case '[':
		v, e := decodeRichTextSequence(raw)
		if e != nil {
			return nil, e
		}
		return RichTextSequence(v), nil
	case '{':
		return decodeObjectUnion(raw, DecodeRichText)
	default:
		if isNullJSON(raw) {
			return nil, nil
		}
		return nil, ErrResponse
	}
}

func decodeRichTextSequence(data json.RawMessage) ([]RichText, error) {
	if !boundedUnion(data) {
		return nil, errUnionDepth
	}
	if isNullJSON(data) {
		return nil, nil
	}
	var items []json.RawMessage
	if e := json.Unmarshal(data, &items); e != nil {
		return nil, e
	}
	result := make([]RichText, len(items))
	for i, r := range items {
		v, e := DecodeRichTextJSON(r)
		if e != nil {
			return nil, e
		}
		if v == nil {
			return nil, ErrResponse
		}
		result[i] = v
	}
	return result, nil
}

func (v *RichTextSequence) UnmarshalJSON(data []byte) error {
	items, e := decodeRichTextSequence(data)
	if e == nil {
		*v = RichTextSequence(items)
	}
	return e
}

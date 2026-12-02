package runtime

import (
	"errors"
	"sort"
	"strings"
	"unicode/utf8"

	formathtml "github.com/i-execute/GTG/html"
	"github.com/i-execute/GTG/tl"
)

var ErrFormat = errors.New("gtg runtime: format rejected")

type Entity struct {
	Type     string
	Offset   int
	Length   int
	URL      string
	Language string
}

type FormattedText struct {
	Text     string
	Entities []Entity
}

func Plain(text string) FormattedText {
	return FormattedText{Text: text}
}

func FormatHTML(source string) (FormattedText, error) {
	document, err := formathtml.Parse(source)
	if err != nil {
		return FormattedText{}, err
	}
	result := FormattedText{Text: document.Text, Entities: make([]Entity, 0, len(document.Entities))}
	for _, value := range document.Entities {
		entity, ok := htmlEntity(value)
		if !ok {
			return FormattedText{}, ErrFormat
		}
		result.Entities = append(result.Entities, entity)
	}
	return result, nil
}

func FormatMarkdown(source string) (FormattedText, error) {
	if !utf8.ValidString(source) || len(source) > 1<<20 {
		return FormattedText{}, ErrFormat
	}
	type opened struct {
		marker string
		kind   string
		start  int
	}
	var output strings.Builder
	output.Grow(len(source))
	stack := make([]opened, 0, 8)
	entities := make([]Entity, 0, 8)
	offset := 0
	for index := 0; index < len(source); {
		if source[index] == '\\' {
			if index+1 >= len(source) {
				return FormattedText{}, ErrFormat
			}
			runeValue, width := utf8.DecodeRuneInString(source[index+1:])
			output.WriteRune(runeValue)
			offset += utf16Width(runeValue)
			index += width + 1
			continue
		}
		if source[index] == '[' {
			if end, target, ok := markdownLink(source, index); ok {
				label := source[index+1 : end]
				if strings.ContainsAny(label, "\r\n") || target == "" {
					return FormattedText{}, ErrFormat
				}
				for _, runeValue := range label {
					output.WriteRune(runeValue)
					offset += utf16Width(runeValue)
				}
				length := utf16Length(label)
				if length == 0 {
					return FormattedText{}, ErrFormat
				}
				entities = append(entities, Entity{Type: "text_link", Offset: offset - length, Length: length, URL: target})
				index = end + len(target) + 3
				continue
			}
		}
		marker, kind := markdownMarker(source[index:])
		if marker != "" {
			if len(stack) != 0 && stack[len(stack)-1].marker == marker {
				entry := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				if offset > entry.start {
					entities = append(entities, Entity{Type: entry.kind, Offset: entry.start, Length: offset - entry.start})
				}
				index += len(marker)
				continue
			}
			stack = append(stack, opened{marker: marker, kind: kind, start: offset})
			index += len(marker)
			continue
		}
		runeValue, width := utf8.DecodeRuneInString(source[index:])
		output.WriteRune(runeValue)
		offset += utf16Width(runeValue)
		index += width
	}
	if len(stack) != 0 {
		return FormattedText{}, ErrFormat
	}
	sort.SliceStable(entities, func(i, j int) bool {
		if entities[i].Offset != entities[j].Offset {
			return entities[i].Offset < entities[j].Offset
		}
		if entities[i].Length != entities[j].Length {
			return entities[i].Length > entities[j].Length
		}
		return entities[i].Type < entities[j].Type
	})
	return FormattedText{Text: output.String(), Entities: entities}, nil
}

func (x FormattedText) entityParams() []any {
	result := make([]any, 0, len(x.Entities))
	for _, entity := range x.Entities {
		value := map[string]any{"type": entity.Type, "offset": entity.Offset, "length": entity.Length}
		if entity.URL != "" {
			value["url"] = entity.URL
		}
		if entity.Language != "" {
			value["language"] = entity.Language
		}
		result = append(result, value)
	}
	return result
}

func htmlEntity(value tl.Dynamic) (Entity, bool) {
	offset, offsetOK := intField(value.Fields["offset"])
	length, lengthOK := intField(value.Fields["length"])
	if !offsetOK || !lengthOK || offset < 0 || length <= 0 {
		return Entity{}, false
	}
	entity := Entity{Offset: offset, Length: length}
	switch value.Name {
	case "messageEntityBold":
		entity.Type = "bold"
	case "messageEntityItalic":
		entity.Type = "italic"
	case "messageEntityUnderline":
		entity.Type = "underline"
	case "messageEntityStrike":
		entity.Type = "strikethrough"
	case "messageEntitySpoiler":
		entity.Type = "spoiler"
	case "messageEntityCode":
		entity.Type = "code"
	case "messageEntityPre":
		entity.Type = "pre"
		entity.Language, _ = value.Fields["language"].(string)
	case "messageEntityTextUrl":
		entity.Type = "text_link"
		entity.URL, _ = value.Fields["url"].(string)
		if entity.URL == "" {
			return Entity{}, false
		}
	case "messageEntityCustomEmoji":
		entity.Type = "custom_emoji"
	case "messageEntityBlockquote":
		entity.Type = "blockquote"
	default:
		return Entity{}, false
	}
	return entity, true
}

func markdownMarker(value string) (string, string) {
	switch {
	case strings.HasPrefix(value, "**"):
		return "**", "bold"
	case strings.HasPrefix(value, "__"):
		return "__", "italic"
	case strings.HasPrefix(value, "~~"):
		return "~~", "strikethrough"
	case strings.HasPrefix(value, "||"):
		return "||", "spoiler"
	case strings.HasPrefix(value, "`"):
		return "`", "code"
	}
	return "", ""
}

func markdownLink(source string, start int) (int, string, bool) {
	close := strings.Index(source[start+1:], "](")
	if close < 0 {
		return 0, "", false
	}
	close += start + 1
	targetStart := close + 2
	targetEnd := strings.IndexByte(source[targetStart:], ')')
	if targetEnd < 0 {
		return 0, "", false
	}
	targetEnd += targetStart
	return close, source[targetStart:targetEnd], true
}

func intField(value any) (int, bool) {
	switch value := value.(type) {
	case int:
		return value, true
	case int32:
		return int(value), true
	case int64:
		if int64(int(value)) == value {
			return int(value), true
		}
	}
	return 0, false
}

func utf16Length(value string) int {
	result := 0
	for _, runeValue := range value {
		result += utf16Width(runeValue)
	}
	return result
}

func utf16Width(value rune) int {
	if value > 0xffff {
		return 2
	}
	return 1
}

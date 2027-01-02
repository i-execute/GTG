package runtime

import (
	"encoding/json"
	"errors"
	"github.com/i-execute/GTG/entities"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	formathtml "github.com/i-execute/GTG/html"
	"github.com/i-execute/GTG/tl"
)

var ErrFormat = errors.New("gtg runtime: format rejected")

type Entity struct {
	native         *nativeEntityData
	Type           string
	Offset         int
	Length         int
	URL            string
	Language       string
	User           *User
	CustomEmojiID  string
	UnixTime       *int64
	DateTimeFormat string
	Raw            []byte
}

type FormattedText struct {
	Text     string
	Entities []Entity
}

func (x FormattedText) validEntityRanges() bool {
	if len(x.Entities) == 0 {
		return true
	}
	if !utf8.ValidString(x.Text) {
		return false
	}
	n, first := 0, len(x.Text)
	for i, r := range x.Text {
		if r > 0xffff {
			first = i
			break
		}
		n++
	}
	if first == len(x.Text) {
		for _, e := range x.Entities {
			if e.Offset < 0 || e.Length <= 0 || e.Length > n || e.Offset > n-e.Length {
				return false
			}
		}
		return true
	}

	unitsLeft := len(x.Text) - first
	words := 1 + unitsLeft/64
	if len(x.Entities) > 16 && words <= len(x.Entities)*2 {
		return x.validDenseBoundaries(first, n, words)
	}
	// Only requested boundaries can be invalid. A long emoji message with a
	// single formatting span must not allocate an entry for each surrogate.
	var stack [32]int
	edges := stack[:0]
	for _, e := range x.Entities {
		if e.Offset < 0 || e.Length <= 0 || e.Length > len(x.Text) || e.Offset > len(x.Text)-e.Length {
			return false
		}
		if e.Offset > n {
			edges = append(edges, e.Offset)
		}
		if end := e.Offset + e.Length; end > n {
			edges = append(edges, end)
		}
	}
	if len(edges) == 0 {
		return true
	}
	sort.Ints(edges)
	for _, r := range x.Text[first:] {
		n++
		if r > 0xffff {
			n++
		}
		if edges[0] < n {
			return false
		}
		for edges[0] == n {
			edges = edges[1:]
			if len(edges) == 0 {
				return true
			}
		}
	}
	return false
}

func (x FormattedText) validDenseBoundaries(first, prefix, words int) bool {
	var stack [32]uint64
	var split []uint64
	if words <= len(stack) {
		split = stack[:words]
	} else {
		split = make([]uint64, words)
	}
	n := prefix
	for _, r := range x.Text[first:] {
		n++
		if r > 0xffff {
			p := n - prefix
			split[p/64] |= uint64(1) << uint(p%64)
			n++
		}
	}
	isSplit := func(p int) bool {
		p -= prefix
		return p > 0 && split[p/64]&(uint64(1)<<uint(p%64)) != 0
	}
	for _, e := range x.Entities {
		if e.Offset < 0 || e.Length <= 0 || e.Length > n || e.Offset > n-e.Length || isSplit(e.Offset) || isSplit(e.Offset+e.Length) {
			return false
		}
	}
	return true
}

func (x FormattedText) MTProtoEntities() ([]tl.Dynamic, error) {
	return x.MTProtoEntitiesWithCache(nil)
}

func (x FormattedText) MTProtoEntitiesWithCache(cache *entities.Cache) ([]tl.Dynamic, error) {
	if len(x.Entities) == 0 {
		if !utf8.ValidString(x.Text) {
			return nil, ErrFormat
		}
		return nil, nil
	}
	if !x.validEntityRanges() {
		return nil, ErrFormat
	}
	result := make([]tl.Dynamic, 0, len(x.Entities))
	for _, e := range x.Entities {
		ent, err := e.mtprotoEntity(cache)
		if err != nil {
			return nil, err
		}
		result = append(result, ent)
	}
	return result, nil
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

func (x FormattedText) entityParams() ([]any, error) {
	if !x.validEntityRanges() {
		return nil, ErrFormat
	}
	result := make([]any, 0, len(x.Entities))
	for _, entity := range x.Entities {
		if entity.native != nil && entity.native != htmlIDMention {
			return nil, ErrFormat
		}
		typ := entity.Type
		if typ == "" {
			return nil, ErrFormat
		}
		if typ == "strike" {
			typ = "strikethrough"
		}
		value := map[string]any{"type": typ, "offset": entity.Offset, "length": entity.Length}
		if len(entity.Raw) > 0 {
			var original map[string]json.RawMessage
			if err := json.Unmarshal(entity.Raw, &original); err != nil || original == nil {
				return nil, ErrFormat
			}
			var rawType string
			if json.Unmarshal(original["type"], &rawType) == nil && rawType == typ {
				for k, v := range original {
					switch k {
					case "type", "offset", "length", "url", "language", "custom_emoji_id", "user", "unix_time", "date_time_format":
						continue
					}
					value[k] = v
				}
			}
		}
		switch typ {
		case "date_time":
			if entity.UnixTime == nil {
				return nil, ErrFormat
			}
			if _, ok := dateTimeOptions(entity.DateTimeFormat); !ok {
				return nil, ErrFormat
			}
			value["unix_time"] = *entity.UnixTime
			if entity.DateTimeFormat != "" {
				value["date_time_format"] = entity.DateTimeFormat
			}
		case "text_link":
			if entity.URL == "" {
				return nil, ErrFormat
			}
			value["url"] = entity.URL
		case "pre":
			if entity.Language != "" {
				value["language"] = entity.Language
			}
		case "custom_emoji":
			if entity.CustomEmojiID == "" {
				return nil, ErrFormat
			}
			value["custom_emoji_id"] = entity.CustomEmojiID
		case "text_mention":
			u := entity.User
			if u == nil || u.ID <= 0 {
				return nil, ErrFormat
			}
			if entity.native == htmlIDMention {
				value["type"] = "text_link"
				value["url"] = "tg://user?id=" + strconv.FormatInt(u.ID, 10)
				break
			}
			user := map[string]any{"id": u.ID, "is_bot": u.IsBot, "first_name": u.FirstName.String()}
			if len(u.LastName) > 0 {
				user["last_name"] = u.LastName.String()
			}
			if len(u.Username) > 0 {
				user["username"] = u.Username.String()
			}
			value["user"] = user
		}
		result = append(result, value)
	}
	return result, nil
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
	case "messageEntityMentionName":
		id, ok := dynamicInt64(value.Fields["user_id"])
		if !ok || id <= 0 {
			return Entity{}, false
		}
		entity.Type = "text_mention"
		entity.User = &User{ID: id}
		entity.native = htmlIDMention
	case "messageEntityTextUrl":
		entity.Type = "text_link"
		entity.URL, _ = value.Fields["url"].(string)
		if entity.URL == "" {
			return Entity{}, false
		}
	case "messageEntityCustomEmoji":
		id, ok := dynamicInt64(value.Fields["document_id"])
		if !ok || id <= 0 {
			return Entity{}, false
		}
		entity.Type = "custom_emoji"
		entity.CustomEmojiID = strconv.FormatInt(id, 10)
	case "messageEntityBlockquote":
		entity.Type = "blockquote"
		if dynamicBool(value.Fields["collapsed"]) {
			entity.Type = "expandable_blockquote"
		}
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

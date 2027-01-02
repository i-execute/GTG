package html

import (
	"errors"
	stdhtml "html"
	"math"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/i-execute/GTG/tl"
)

var (
	ErrHTML  = errors.New("gtg: invalid HTML message")
	ErrLimit = errors.New("gtg: HTML message limit")
)

const (
	maxInput    = 1 << 20
	maxDepth    = 64
	maxEntities = 4096
)

type Document struct {
	Text     string
	Entities []tl.Dynamic
}

type kind uint8

const (
	kindNone kind = iota
	kindBold
	kindItalic
	kindUnderline
	kindStrike
	kindSpoiler
	kindCode
	kindPre
	kindTextURL
	kindMentionName
	kindCustomEmoji
	kindBlockquote
)

type attribute struct {
	name  string
	value string
	bare  bool
}

type opened struct {
	name       string
	kind       kind
	start      int32
	value      string
	identifier int64
	collapsed  bool
}

type parser struct {
	out      strings.Builder
	offset   int32
	stack    []opened
	entities []tl.Dynamic
}

func Parse(source string) (Document, error) {
	if len(source) > maxInput {
		return Document{}, ErrLimit
	}
	if !utf8.ValidString(source) {
		return Document{}, ErrHTML
	}
	result := parser{}
	result.out.Grow(len(source))
	for index := 0; index < len(source); {
		next := strings.IndexByte(source[index:], '<')
		if next < 0 {
			if err := result.text(source[index:]); err != nil {
				return Document{}, err
			}
			break
		}
		next += index
		if err := result.text(source[index:next]); err != nil {
			return Document{}, err
		}
		end, ok := tagEnd(source, next)
		if !ok {
			return Document{}, ErrHTML
		}
		if err := result.tag(source[next+1 : end]); err != nil {
			return Document{}, err
		}
		index = end + 1
	}
	if len(result.stack) != 0 {
		return Document{}, ErrHTML
	}
	text, entities := trimDocument(result.out.String(), result.entities)
	sort.SliceStable(entities, func(left, right int) bool {
		leftOffset := entities[left].Fields["offset"].(int32)
		rightOffset := entities[right].Fields["offset"].(int32)
		if leftOffset != rightOffset {
			return leftOffset < rightOffset
		}
		leftLength := entities[left].Fields["length"].(int32)
		rightLength := entities[right].Fields["length"].(int32)
		if leftLength != rightLength {
			return leftLength > rightLength
		}
		return entities[left].Name < entities[right].Name
	})
	entities = dedupEntities(entities)
	return Document{Text: text, Entities: entities}, nil
}

func (x *parser) text(value string) error {
	value = stdhtml.UnescapeString(value)
	if strings.IndexByte(value, 0) >= 0 {
		return ErrHTML
	}
	for _, value := range value {
		if x.offset > math.MaxInt32-int32(utf16Width(value)) {
			return ErrLimit
		}
		x.offset += int32(utf16Width(value))
	}
	x.out.WriteString(value)
	return nil
}

func (x *parser) tag(value string) error {
	name, attrs, close, self, err := parseTag(value)
	if err != nil {
		return err
	}
	if close {
		return x.close(name)
	}
	if name == "br" {
		if len(attrs) != 0 {
			return ErrHTML
		}
		return x.text("\n")
	}
	if self || len(x.stack) == maxDepth {
		return ErrHTML
	}
	return x.open(name, attrs)
}

func (x *parser) open(name string, attrs []attribute) error {
	entry := opened{name: name, start: x.offset}
	switch name {
	case "b", "strong":
		if len(attrs) != 0 {
			return ErrHTML
		}
		entry.kind = kindBold
	case "i", "em":
		if len(attrs) != 0 {
			return ErrHTML
		}
		entry.kind = kindItalic
	case "u", "ins":
		if len(attrs) != 0 {
			return ErrHTML
		}
		entry.kind = kindUnderline
	case "s", "strike", "del":
		if len(attrs) != 0 {
			return ErrHTML
		}
		entry.kind = kindStrike
	case "tg-spoiler":
		if len(attrs) != 0 {
			return ErrHTML
		}
		entry.kind = kindSpoiler
	case "span":
		if len(attrs) != 1 || attrs[0].name != "class" || !classHas(attrs[0].value, "tg-spoiler") {
			return ErrHTML
		}
		entry.kind = kindSpoiler
	case "code":
		if len(x.stack) != 0 && x.stack[len(x.stack)-1].kind == kindPre {
			if len(attrs) > 1 || len(attrs) == 1 && attrs[0].name != "class" {
				return ErrHTML
			}
			if len(attrs) == 1 {
				language, ok := languageClass(attrs[0].value)
				if !ok {
					return ErrHTML
				}
				x.stack[len(x.stack)-1].value = language
			}
			entry.kind = kindNone
		} else {
			if len(attrs) != 0 {
				return ErrHTML
			}
			entry.kind = kindCode
		}
	case "pre":
		if len(attrs) != 0 {
			return ErrHTML
		}
		entry.kind = kindPre
	case "a":
		if len(attrs) != 1 || attrs[0].name != "href" || attrs[0].bare || attrs[0].value == "" {
			return ErrHTML
		}
		resolvedKind, target, identifier, err := linkKind(attrs[0].value)
		if err != nil {
			return err
		}
		entry.kind = resolvedKind
		entry.value = target
		entry.identifier = identifier
	case "tg-emoji":
		if len(attrs) != 1 || attrs[0].name != "emoji-id" || attrs[0].bare {
			return ErrHTML
		}
		identifier, err := strconv.ParseInt(attrs[0].value, 10, 64)
		if err != nil || identifier <= 0 {
			return ErrHTML
		}
		entry.kind = kindCustomEmoji
		entry.identifier = identifier
	case "blockquote":
		if len(attrs) > 1 || len(attrs) == 1 && attrs[0].name != "expandable" {
			return ErrHTML
		}
		entry.kind = kindBlockquote
		entry.collapsed = len(attrs) == 1
	default:
		return ErrHTML
	}
	if x.insideCodeOrPre() || (entry.kind == kindBlockquote && x.insideKind(kindBlockquote)) {
		entry.kind = kindNone
	}
	x.stack = append(x.stack, entry)
	return nil
}

func (x *parser) insideCodeOrPre() bool {
	for _, s := range x.stack {
		if s.kind == kindCode || s.kind == kindPre {
			return true
		}
	}
	return false
}

func (x *parser) insideKind(target kind) bool {
	for _, s := range x.stack {
		if s.kind == target {
			return true
		}
	}
	return false
}

func (x *parser) close(name string) error {
	if len(x.stack) == 0 {
		return ErrHTML
	}
	entry := x.stack[len(x.stack)-1]
	if entry.name != name {
		return ErrHTML
	}
	x.stack = x.stack[:len(x.stack)-1]
	length := x.offset - entry.start
	if length == 0 || entry.kind == kindNone {
		return nil
	}
	if len(x.entities) == maxEntities {
		return ErrLimit
	}
	entity, err := dynamic(entry, length)
	if err != nil {
		return err
	}
	x.entities = append(x.entities, entity)
	return nil
}

func dynamic(entry opened, length int32) (tl.Dynamic, error) {
	fields := map[string]any{"offset": entry.start, "length": length}
	switch entry.kind {
	case kindBold:
		return tl.Dynamic{Name: "messageEntityBold", Fields: fields}, nil
	case kindItalic:
		return tl.Dynamic{Name: "messageEntityItalic", Fields: fields}, nil
	case kindUnderline:
		return tl.Dynamic{Name: "messageEntityUnderline", Fields: fields}, nil
	case kindStrike:
		return tl.Dynamic{Name: "messageEntityStrike", Fields: fields}, nil
	case kindSpoiler:
		return tl.Dynamic{Name: "messageEntitySpoiler", Fields: fields}, nil
	case kindCode:
		return tl.Dynamic{Name: "messageEntityCode", Fields: fields}, nil
	case kindPre:
		fields["language"] = entry.value
		return tl.Dynamic{Name: "messageEntityPre", Fields: fields}, nil
	case kindTextURL:
		fields["url"] = entry.value
		return tl.Dynamic{Name: "messageEntityTextUrl", Fields: fields}, nil
	case kindMentionName:
		fields["user_id"] = entry.identifier
		return tl.Dynamic{Name: "messageEntityMentionName", Fields: fields}, nil
	case kindCustomEmoji:
		fields["document_id"] = entry.identifier
		return tl.Dynamic{Name: "messageEntityCustomEmoji", Fields: fields}, nil
	case kindBlockquote:
		fields["flags"] = int32(0)
		if entry.collapsed {
			fields["collapsed"] = true
		}
		return tl.Dynamic{Name: "messageEntityBlockquote", Fields: fields}, nil
	}
	return tl.Dynamic{}, ErrHTML
}

func parseTag(value string) (string, []attribute, bool, bool, error) {
	value = strings.TrimSpace(value)
	if value == "" || value[0] == '!' || value[0] == '?' {
		return "", nil, false, false, ErrHTML
	}
	if value[0] == '/' {
		name, tail, ok := identifier(value[1:])
		if !ok || strings.TrimSpace(tail) != "" {
			return "", nil, false, false, ErrHTML
		}
		return name, nil, true, false, nil
	}
	name, tail, ok := identifier(value)
	if !ok {
		return "", nil, false, false, ErrHTML
	}
	attrs := make([]attribute, 0, 2)
	self := false
	for {
		tail = strings.TrimLeft(tail, " \t\r\n")
		if tail == "" {
			break
		}
		if tail[0] == '/' {
			if strings.TrimSpace(tail[1:]) != "" {
				return "", nil, false, false, ErrHTML
			}
			self = true
			break
		}
		attributeName, remaining, ok := identifier(tail)
		if !ok {
			return "", nil, false, false, ErrHTML
		}
		entry := attribute{name: attributeName, bare: true}
		remaining = strings.TrimLeft(remaining, " \t\r\n")
		if strings.HasPrefix(remaining, "=") {
			entry.bare = false
			entry.value, remaining, ok = attributeValue(remaining[1:])
			if !ok || strings.IndexByte(entry.value, 0) >= 0 {
				return "", nil, false, false, ErrHTML
			}
			entry.value = stdhtml.UnescapeString(entry.value)
		}
		for _, previous := range attrs {
			if previous.name == entry.name {
				return "", nil, false, false, ErrHTML
			}
		}
		attrs = append(attrs, entry)
		tail = remaining
	}
	return name, attrs, false, self, nil
}

func identifier(value string) (string, string, bool) {
	index := 0
	for index < len(value) && (value[index] >= 'a' && value[index] <= 'z' || value[index] >= 'A' && value[index] <= 'Z' || value[index] >= '0' && value[index] <= '9' || value[index] == '-') {
		index++
	}
	if index == 0 {
		return "", value, false
	}
	return strings.ToLower(value[:index]), value[index:], true
}

func attributeValue(value string) (string, string, bool) {
	value = strings.TrimLeft(value, " \t\r\n")
	if value == "" {
		return "", value, false
	}
	if value[0] == '\'' || value[0] == '"' {
		quote := value[0]
		index := strings.IndexByte(value[1:], quote)
		if index < 0 {
			return "", value, false
		}
		return value[1 : index+1], value[index+2:], true
	}
	index := strings.IndexAny(value, " \t\r\n/")
	if index < 0 {
		return value, "", true
	}
	if index == 0 {
		return "", value, false
	}
	return value[:index], value[index:], true
}

func tagEnd(value string, start int) (int, bool) {
	quote := byte(0)
	for index := start + 1; index < len(value); index++ {
		if quote != 0 {
			if value[index] == quote {
				quote = 0
			}
			continue
		}
		if value[index] == '\'' || value[index] == '"' {
			quote = value[index]
			continue
		}
		if value[index] == '>' {
			return index, true
		}
	}
	return 0, false
}

func linkKind(value string) (kind, string, int64, error) {
	parsed, err := url.Parse(value)
	if err != nil || parsed.String() != value || strings.IndexFunc(value, func(value rune) bool { return value <= 0x20 || value == 0x7f }) >= 0 {
		return kindNone, "", 0, ErrHTML
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme == "tg" && parsed.Path == "" && parsed.Fragment == "" {
		switch strings.ToLower(parsed.Host) {
		case "user":
			identifier, ok := positiveID(parsed)
			if ok {
				return kindMentionName, "", identifier, nil
			}
			return kindNone, "", 0, ErrHTML
		case "emoji":
			identifier, ok := positiveID(parsed)
			if ok {
				return kindCustomEmoji, "", identifier, nil
			}
			return kindNone, "", 0, ErrHTML
		}
	}
	switch scheme {
	case "http", "https":
		if parsed.Host == "" {
			return kindNone, "", 0, ErrHTML
		}
	case "mailto":
		if parsed.Opaque == "" || parsed.Host != "" {
			return kindNone, "", 0, ErrHTML
		}
	case "tg":
	default:
		return kindNone, "", 0, ErrHTML
	}
	return kindTextURL, value, 0, nil
}

func positiveID(value *url.URL) (int64, bool) {
	query := value.Query()
	if len(query) != 1 || len(query["id"]) != 1 {
		return 0, false
	}
	identifier, err := strconv.ParseInt(query.Get("id"), 10, 64)
	return identifier, err == nil && identifier > 0
}

func classHas(value, target string) bool {
	for _, value := range strings.Fields(value) {
		if value == target {
			return true
		}
	}
	return false
}

func languageClass(value string) (string, bool) {
	for _, value := range strings.Fields(value) {
		if language, ok := strings.CutPrefix(value, "language-"); ok && language != "" {
			return language, true
		}
	}
	return "", false
}

func utf16Width(value rune) int {
	if value > 0xffff {
		return 2
	}
	return 1
}

// trimDocument strips leading and trailing whitespace from the message text to
// match Telegram's server-side trimming, shifts and clamps every entity into
// the trimmed UTF-16 bounds, and trims boundary whitespace on non-code/non-pre
// entities (such as trailing newlines before </blockquote>) so Telegram never
// rejects the message with ENTITY_BOUNDS_INVALID.
func trimDocument(text string, entities []tl.Dynamic) (string, []tl.Dynamic) {
	runes := []rune(text)
	lead := 0
	for lead < len(runes) && unicode.IsSpace(runes[lead]) {
		lead++
	}
	trail := len(runes)
	for trail > lead && unicode.IsSpace(runes[trail-1]) {
		trail--
	}
	if lead == trail {
		return "", nil
	}
	var leadU16 int32
	for _, r := range runes[:lead] {
		leadU16 += int32(utf16Width(r))
	}
	trimmed := runes[lead:trail]
	trimmedText := string(trimmed)
	if len(entities) == 0 {
		return trimmedText, nil
	}

	u16Pos := make([]int32, len(trimmed)+1)
	for i, r := range trimmed {
		u16Pos[i+1] = u16Pos[i] + int32(utf16Width(r))
	}
	totalU16 := u16Pos[len(trimmed)]

	out := make([]tl.Dynamic, 0, len(entities))
	for _, ent := range entities {
		origOff := ent.Fields["offset"].(int32)
		origLen := ent.Fields["length"].(int32)
		start := origOff - leadU16
		end := origOff + origLen - leadU16
		if start < 0 {
			start = 0
		}
		if end > totalU16 {
			end = totalU16
		}
		if end <= start {
			continue
		}
		lo := sort.Search(len(u16Pos), func(i int) bool { return u16Pos[i] >= start })
		hi := sort.Search(len(u16Pos), func(i int) bool { return u16Pos[i] >= end })
		if hi > len(trimmed) {
			hi = len(trimmed)
		}
		if lo >= hi {
			continue
		}
		if ent.Name != "messageEntityPre" && ent.Name != "messageEntityCode" && ent.Name != "messageEntityCustomEmoji" {
			for lo < hi && unicode.IsSpace(trimmed[lo]) {
				lo++
			}
			for hi > lo && unicode.IsSpace(trimmed[hi-1]) {
				hi--
			}
		}
		newStart := u16Pos[lo]
		newLen := u16Pos[hi] - newStart
		if newLen <= 0 {
			continue
		}
		ent.Fields["offset"] = newStart
		ent.Fields["length"] = newLen
		out = append(out, ent)
	}
	return trimmedText, out
}

func dedupEntities(entities []tl.Dynamic) []tl.Dynamic {
	if len(entities) <= 1 {
		return entities
	}
	out := entities[:0]
	for _, ent := range entities {
		if len(out) > 0 {
			prev := out[len(out)-1]
			if prev.Name == ent.Name &&
				prev.Fields["offset"].(int32) == ent.Fields["offset"].(int32) &&
				prev.Fields["length"].(int32) == ent.Fields["length"].(int32) {
				continue
			}
		}
		out = append(out, ent)
	}
	return out
}

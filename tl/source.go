package tl

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/i-execute/GTG/internal/tltext"
)

var ErrParse = errors.New("gtg: invalid TL schema source")

// ParseSchema builds an indexed TL schema directly from sources. Neither source
// byte slices nor caller-owned metadata are retained as mutable references.
func ParseSchema(sources ...[]byte) (*Schema, error) {
	var all []Declaration
	for i, source := range sources {
		items, err := ParseDeclarations(string(source))
		if err != nil {
			return nil, fmt.Errorf("schema source %d: %w", i+1, err)
		}
		if all == nil {
			all = items
		} else {
			all = append(all, items...)
		}
	}
	if len(all) == 0 {
		return nil, ErrSchema
	}
	return buildOwned(all)
}

// ParseDeclarations reads a TL document into detached declaration metadata.
// The caller owns the returned declaration and field slices.
func ParseDeclarations(text string) ([]Declaration, error) {
	function := false
	estDecls := min(4096, strings.Count(text, ";\n")+1)
	result := make([]Declaration, 0, estDecls)
	fieldSlab := make([]Field, 0, estDecls*4)
	scanner := tltext.New(text)
	for {
		line, lineNumber, ok := scanner.Next()
		if !ok {
			break
		}
		if line == "---functions---" {
			function = true
			continue
		}
		if line == "---types---" {
			function = false
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			return nil, fmt.Errorf("%w at line %d: missing '='", ErrParse, lineNumber)
		}
		head := firstToken(line[:eq])
		if strings.IndexByte(head, '#') < 0 && nativePrelude(line[:len(line)-1], head) {
			continue
		}
		var declaration Declaration
		var err error
		declaration, fieldSlab, err = parseLine(line[:len(line)-1], head, eq, function, fieldSlab)
		if err != nil {
			if compact := tltext.CompactTypePunctuation(line); compact != line {
				eq = strings.IndexByte(compact, '=')
				declaration, fieldSlab, err = parseLine(compact[:len(compact)-1], firstToken(compact[:eq]), eq, function, fieldSlab)
			}
		}
		if err != nil {
			return nil, fmt.Errorf("%w at line %d", err, lineNumber)
		}
		result = append(result, declaration)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrParse, err)
	}
	if len(result) == 0 {
		return nil, ErrParse
	}
	return deduplicate(result)
}

func isASCIISpace(b byte) bool {
	return b == ' ' || b-'\t' <= '\r'-'\t'
}

func trimSpaceASCII(s string) string {
	start := 0
	for start < len(s) && isASCIISpace(s[start]) {
		start++
	}
	end := len(s)
	for end > start && isASCIISpace(s[end-1]) {
		end--
	}
	s = s[start:end]
	if len(s) > 0 && (s[0] >= 0x80 || s[len(s)-1] >= 0x80) {
		return strings.TrimSpace(s)
	}
	return s
}

func firstToken(s string) string {
	for i := 0; i < len(s); i++ {
		if isASCIISpace(s[i]) {
			return s[:i]
		}
		if s[i] >= 0x80 {
			if space := strings.IndexFunc(s, unicode.IsSpace); space >= 0 {
				return s[:space]
			}
			return s
		}
	}
	return s
}

func nextToken(s string, pos int) (string, int) {
	for pos < len(s) {
		if isASCIISpace(s[pos]) {
			pos++
			continue
		}
		if s[pos] >= utf8.RuneSelf {
			r, size := utf8.DecodeRuneInString(s[pos:])
			if unicode.IsSpace(r) {
				pos += size
				continue
			}
		}
		break
	}
	if pos >= len(s) {
		return "", pos
	}
	start := pos
	for pos < len(s) {
		if c := s[pos]; c <= ' ' && isASCIISpace(c) {
			break
		}
		if s[pos] >= 0x80 {
			// Fallback for non-ASCII whitespace inside line.
			rest := s[start:]
			if idx := strings.IndexFunc(rest, unicode.IsSpace); idx >= 0 {
				return rest[:idx], start + idx
			}
			return rest, len(s)
		}
		pos++
	}
	return s[start:pos], pos
}

func wrapperPrefix(short, full Declaration) bool {
	if !short.Function || !full.Function || short.Result != "Error" ||
		len(short.Name) != len(full.Name)+len("Prefix") || !strings.HasSuffix(short.Name, "Prefix") ||
		short.Name[:len(full.Name)] != full.Name || len(full.Fields) != len(short.Fields)+1 ||
		!slices.Equal(short.Fields, full.Fields[:len(short.Fields)]) {
		return false
	}
	last := full.Fields[len(short.Fields)]
	return last.Flag == -1 && last.Name == "query" && strings.HasPrefix(last.Type, "!") && len(last.Type) > 1 && last.Type[1:] == full.Result
}

func deduplicate(input []Declaration) ([]Declaration, error) {
	indexes := make(map[uint32]int, len(input))
	result := input[:0]
	for _, declaration := range input {
		index, exists := indexes[declaration.Constructor]
		if !exists {
			indexes[declaration.Constructor] = len(result)
			result = append(result, declaration)
			continue
		}
		current := result[index]
		switch {
		case wrapperPrefix(current, declaration):
			result[index] = declaration
		case wrapperPrefix(declaration, current):
		default:
			return nil, fmt.Errorf("%w: conflicting wire ID %08x for %s/%s", ErrParse, declaration.Constructor, current.Name, declaration.Name)
		}
	}
	clear(input[len(result):])
	if len(result) < cap(result)/2 {
		return slices.Clone(result), nil
	}
	return result, nil
}

func parseLine(line string, first string, eq int, function bool, fieldSlab []Field) (Declaration, []Field, error) {
	var result Declaration
	lhs := line[:eq]
	resultName := trimSpaceASCII(line[eq+1:])
	pos := len(first)
	if first == "" || resultName == "" {
		return result, fieldSlab, ErrParse
	}
	name, id, ok := strings.Cut(first, "#")
	if ok {
		if name == "" || len(id) == 0 || len(id) > 8 {
			return result, fieldSlab, ErrParse
		}
		constructor, err := strconv.ParseUint(id, 16, 32)
		if err != nil {
			return result, fieldSlab, ErrParse
		}
		result.Constructor = uint32(constructor)
	} else {
		id, err := implicitConstructor(line, first, eq)
		if err != nil {
			return result, fieldSlab, err
		}
		result.Constructor = id
	}
	result.Name = name
	if strings.IndexByte(resultName, '<') >= 0 {
		resultName = tltext.CompactTypePunctuation(resultName)
	}
	result.Result = resultName
	result.Function = function
	fieldStart := len(fieldSlab)
	for {
		var token string
		token, pos = nextToken(lhs, pos)
		if token == "" {
			break
		}
		if token[0] == '{' && token[len(token)-1] == '}' {
			continue
		}
		if token == "#" || token == "[" || token == "]" || token == "t" {
			continue
		}
		fname, typ, ok := strings.Cut(token, ":")
		if !ok || fname == "" || typ == "" {
			return Declaration{}, fieldSlab[:fieldStart], ErrParse
		}
		field := Field{Name: fname, Type: typ, Flag: -1}
		if offset := strings.IndexByte(field.Type, '?'); offset > 0 {
			prefix := field.Type[:offset]
			word, bit, ok := strings.Cut(prefix, ".")
			if !ok || word == "" {
				return Declaration{}, fieldSlab[:fieldStart], ErrParse
			}
			flag, err := strconv.Atoi(bit)
			if err != nil || flag < 0 || flag > 31 {
				return Declaration{}, fieldSlab[:fieldStart], ErrParse
			}
			field.Flag = flag
		}
		fieldSlab = append(fieldSlab, field)
	}
	if len(fieldSlab) > fieldStart {
		result.Fields = fieldSlab[fieldStart:len(fieldSlab):len(fieldSlab)]
	}
	return result, fieldSlab, nil
}

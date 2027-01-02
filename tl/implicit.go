package tl

import (
	"strconv"
	"strings"
	"unicode"
)

// The TDLib TL prelude declares intrinsic codecs. Registering int or bytes
// as fieldless objects would give them an incorrect boxed representation.
func nativePrelude(line, head string) bool {
	switch head {
	case "int", "long", "double", "string", "bytes", "int128", "int256", "vector":
	default:
		return false
	}
	s := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, line)
	switch s {
	case "int?=Int", "long?=Long", "double?=Double", "string?=String",
		"bytes=Bytes", "int128=Int128", "int256=Int256", "int1284*[int]=Int128",
		"int2568*[int]=Int256", "vector{t:Type}#[t]=Vectort":
		return true
	}
	return false
}

func ident(s string) bool {
	if len(s) == 0 {
		return false
	}
	start := true
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '.' && !start:
			start = true
			continue
		case c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z':
			start = false
		case !start && (c == '_' || c >= '0' && c <= '9'):
		default:
			return false
		}
	}
	return !start
}

func implicitType(b *strings.Builder, s string) bool {
	if s == "" {
		return false
	}
	if pre, rest, ok := strings.Cut(s, "?"); ok {
		flag, digits, ok := strings.Cut(pre, ".")
		if !ok || !ident(flag) || len(digits) == 0 || len(digits) > 2 {
			return false
		}
		n, e := strconv.ParseUint(digits, 10, 5)
		if e != nil {
			return false
		}
		b.WriteString(flag)
		b.WriteByte('.')
		b.WriteString(strconv.FormatUint(n, 10))
		b.WriteByte('?')
		s = rest
	}
	s = strings.TrimPrefix(s, "!")
	for strings.HasPrefix(s, "Vector<") || strings.HasPrefix(s, "vector<") {
		if !strings.HasSuffix(s, ">") {
			return false
		}
		b.WriteString(s[:6])
		b.WriteByte(' ')
		s = s[7 : len(s)-1]
	}
	if strings.HasPrefix(s, "%") {
		b.WriteByte('%')
		s = s[1:]
	}
	if s != "#" && !ident(s) {
		return false
	}
	b.WriteString(s)
	return true
}

// Implicit IDs use the TL compiler's normalized expression, not the
// historical compatibility heuristic used to audit explicitly assigned IDs.
func implicitConstructor(line, first string, eq int) (uint32, error) {
	if !ident(first) || first[0] < 'a' || first[0] > 'z' {
		return 0, ErrParse
	}
	var b strings.Builder
	b.Grow(len(line))
	b.WriteString(first)
	for pos := len(first); pos < eq; {
		token, next := nextToken(line[:eq], pos)
		pos = next
		if token == "" {
			break
		}
		if strings.HasPrefix(token, "{") && strings.HasSuffix(token, "}") {
			token = token[1 : len(token)-1]
		}
		label, typ, ok := strings.Cut(token, ":")
		if !ok || !ident(label) || strings.Contains(label, ".") {
			return 0, ErrParse
		}
		b.WriteByte(' ')
		b.WriteString(label)
		b.WriteByte(':')
		if !implicitType(&b, typ) {
			return 0, ErrParse
		}
	}
	b.WriteString(" = ")
	if !implicitType(&b, trimSpaceASCII(line[eq+1:])) {
		return 0, ErrParse
	}
	return ConstructorID(b.String()), nil
}

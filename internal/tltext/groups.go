package tltext

import (
	"errors"
	"strings"
	"unicode"
)

var errFieldGroup = errors.New("invalid or unsupported TL field group")

const groupBudget = 16 << 20

func expandedFields(line string, limit int) (string, error) {
	open := strings.IndexByte(line, '(')
	eq := strings.IndexByte(line, '=')
	if eq < 0 {
		return line, nil
	}
	normalized, err := vectorForms(line, eq, open)
	if err != nil {
		return "", err
	}
	if normalized != line {
		if len(normalized)-len(line) > limit {
			return "", errFieldGroup
		}
		line = normalized
		open = strings.IndexByte(line, '(')
		if open < 0 {
			return line, nil
		}
	}
	if open < 0 {
		return line, nil
	}
	line = CompactTypePunctuation(line)
	open = strings.IndexByte(line, '(')
	eq = strings.IndexByte(line, '=')
	if open >= eq {
		return line, nil
	}
	var out strings.Builder
	left := line[:eq]
	write := func(s string) bool {
		if len(s) > limit-out.Len() {
			return false
		}
		out.WriteString(s)
		return true
	}
	for open >= 0 {
		if !write(left[:open]) || !write(" ") {
			return "", errFieldGroup
		}
		group, rest, ok := strings.Cut(left[open+1:], ")")
		if !ok {
			return "", errFieldGroup
		}
		names, typ, ok := strings.Cut(group, ":")
		typ = strings.TrimSpace(typ)
		if !ok || typ == "" || strings.ContainsAny(typ, "():?") || strings.ContainsFunc(typ, unicode.IsSpace) {
			return "", errFieldGroup
		}
		needed := 0
		for name := range strings.FieldsSeq(names) {
			if !fieldName(name) || len(name)+2 > limit-out.Len()-needed || len(typ) > limit-out.Len()-needed-len(name)-2 {
				return "", errFieldGroup
			}
			needed += len(name) + len(typ) + 2
		}
		if needed == 0 {
			return "", errFieldGroup
		}
		out.Grow(needed)
		for name := range strings.FieldsSeq(names) {
			out.WriteString(name)
			out.WriteByte(':')
			out.WriteString(typ)
			out.WriteByte(' ')
		}
		left = rest
		open = strings.IndexByte(left, '(')
	}
	if !write(left) || !write(line[eq:]) {
		return "", errFieldGroup
	}
	return out.String(), nil
}

func fieldName(s string) bool {
	for i := range len(s) {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
			continue
		}
		if i == 0 || c != '_' && (c < '0' || c > '9') {
			return false
		}
	}
	return s != ""
}

package tltext

import "strings"

func tlSpace(c byte) bool {
	return c == ' ' || c >= '\t' && c <= '\r'
}

func decimal(c byte) bool { return c >= '0' && c <= '9' }

func joinTokens(s string, start, end int) bool {
	if start == 0 || end == len(s) {
		return false
	}
	l, r := s[start-1], s[end]
	switch l {
	case ':', '<', '{', '%', '!':
		return true
	case '.':
		return decimal(r)
	case '?':
		i := start - 2
		for i >= 0 && tlSpace(s[i]) {
			i--
		}
		return i >= 0 && decimal(s[i])
	}
	switch r {
	case ':', '<', '>', '}':
		return true
	case '?':
		return decimal(l)
	case '.':
		i := end + 1
		for i < len(s) && tlSpace(s[i]) {
			i++
		}
		return i < len(s) && decimal(s[i])
	}
	return false
}

func CompactTypePunctuation(line string) string {
	var b strings.Builder
	copied := 0
	for i := 0; i < len(line); {
		if !tlSpace(line[i]) {
			i++
			continue
		}
		j := i + 1
		for j < len(line) && tlSpace(line[j]) {
			j++
		}
		if joinTokens(line, i, j) {
			if copied == 0 {
				b.Grow(len(line))
			}
			b.WriteString(line[copied:i])
			copied = j
		}
		i = j
	}
	if copied == 0 {
		return line
	}
	b.WriteString(line[copied:])
	return b.String()
}

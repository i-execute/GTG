package tltext

import (
	"fmt"
	"strings"
	"unicode"
)

type Scanner struct {
	source, rest       string
	line, groupedBytes int
	err                error
}

func New(s string) *Scanner {
	clean, e := WithoutBlockComments(s)
	return &Scanner{source: clean, err: e}
}
func (s *Scanner) Line() int  { return s.line }
func (s *Scanner) Err() error { return s.err }

// WithoutBlockComments retains physical line numbers and real // comments.
func WithoutBlockComments(s string) (string, error) {
	if !strings.Contains(s, "/*") {
		return s, nil
	}
	var b strings.Builder
	b.Grow(len(s))
	for len(s) > 0 {
		i := strings.IndexByte(s, '/')
		if i < 0 {
			b.WriteString(s)
			break
		}
		b.WriteString(s[:i])
		s = s[i:]
		switch {
		case strings.HasPrefix(s, "//"):
			end := strings.IndexByte(s, '\n')
			if end < 0 {
				b.WriteString(s)
				return b.String(), nil
			}
			b.WriteString(s[:end+1])
			s = s[end+1:]
		case strings.HasPrefix(s, "/*"):
			end := strings.Index(s[2:], "*/")
			if end < 0 {
				return "", fmt.Errorf("unterminated block comment")
			}
			end += 4
			b.WriteByte(' ')
			for range strings.Count(s[:end], "\n") {
				b.WriteByte('\n')
			}
			s = s[end:]
		default:
			b.WriteByte('/')
			s = s[1:]
		}
	}
	return b.String(), nil
}

func explicit(s string) bool {
	for i, c := range s {
		switch c {
		case '#':
			return i > 0
		case ':', ';', '{', '}':
			return false
		}
		if unicode.IsSpace(c) {
			return false
		}
	}
	return false
}

func (s *Scanner) sourceLine() string {
	line, rest, _ := strings.Cut(s.source, "\n")
	s.source = rest
	s.line++
	line, _, _ = strings.Cut(line, "//")
	return strings.TrimSpace(line)
}

func (s *Scanner) readSection(line string) (string, int, bool) {
	start := s.line
	next := func(t string) string {
		t = strings.TrimSpace(t)
		for t == "" && s.source != "" {
			t = s.sourceLine()
		}
		return t
	}
	text := next(line[3:])
	var name string
	switch {
	case strings.HasPrefix(text, "functions"):
		name = "functions"
	case strings.HasPrefix(text, "types"):
		name = "types"
	}
	if name != "" {
		text = next(text[len(name):])
		if rest, ok := strings.CutPrefix(text, "---"); ok {
			s.rest = rest
			return "---" + name + "---", start, true
		}
	}
	s.err = fmt.Errorf("invalid section marker at line %d", start)
	return "", 0, false
}

// Next returns one complete TL declaration (including its semicolon) or
// section marker. Ordinary one-line declarations borrow the immutable source;
// storage is assembled only when a declaration spans physical lines.
func (s *Scanner) Next() (string, int, bool) {
	var pending strings.Builder
	start := 0
	for s.err == nil && (s.rest != "" || s.source != "") {
		line := s.rest
		s.rest = ""
		if line == "" {
			line = s.sourceLine()
		} else {
			line = strings.TrimSpace(line)
		}
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "---") {
			if start != 0 {
				s.err = fmt.Errorf("unterminated declaration at line %d", start)
				break
			}
			return s.readSection(line)
		}
		if start != 0 && explicit(line) {
			s.err = fmt.Errorf("unterminated declaration at line %d", start)
			break
		}
		end := strings.IndexByte(line, ';')
		if marker := strings.Index(line, "---"); marker >= 0 && (end < 0 || marker < end) {
			s.err = fmt.Errorf("unterminated declaration before section marker at line %d", s.line)
			break
		}
		if end >= 0 {
			s.rest = line[end+1:]
			line = line[:end+1]
			if start == 0 {
				return s.declaration(line, s.line)
			}
			pending.WriteByte(' ')
			pending.WriteString(line)
			return s.declaration(pending.String(), start)
		}
		if start == 0 {
			start = s.line
		} else {
			pending.WriteByte(' ')
		}
		pending.WriteString(line)
	}
	if start != 0 && s.err == nil {
		s.err = fmt.Errorf("unterminated declaration at line %d", start)
	}
	return "", 0, false
}

func (s *Scanner) declaration(line string, n int) (string, int, bool) {
	expanded, err := expandedFields(line, groupBudget-s.groupedBytes)
	if err != nil {
		s.err = fmt.Errorf("%w at line %d", err, n)
		return "", 0, false
	}
	if len(expanded) > len(line) {
		s.groupedBytes += len(expanded) - len(line)
	}
	return expanded, n, true
}

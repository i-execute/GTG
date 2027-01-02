package tlparse

import (
	"fmt"
	"slices"
	"strings"

	"github.com/i-execute/GTG/internal/tltext"
	"github.com/i-execute/GTG/tl"
)

func sameWire(a, b tl.Declaration) bool {
	return a.Name == b.Name && a.Constructor == b.Constructor && a.Function == b.Function && a.Result == b.Result && slices.Equal(a.Fields, b.Fields)
}

func optionalService(name string) bool {
	switch name {
	case "ping", "destroy_session", "destroy_session_ok", "destroy_session_none":
		return true
	}
	return false
}

// MergeWire accepts an identical active overlay declaration exactly once.
// A manually implemented service is restored only from a matching source comment.
func MergeWire(base, overlay []tl.Declaration, mt string) ([]tl.Declaration, error) {
	mt, err := tltext.WithoutBlockComments(mt)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrParse, err)
	}
	var comments []tl.Declaration
	type shift struct {
		start, end int
		marker     string
	}
	var shifts []shift
	seenMarkers := false
	lineNumber, markerIndex := 0, 0
	section := ""
	for line := range strings.SplitSeq(mt, "\n") {
		lineNumber++
		line = strings.TrimSpace(line)
		line, comment := strings.CutPrefix(line, "//")
		if !comment {
			continue
		}
		line = strings.TrimSpace(line)
		name, _, hasID := strings.Cut(line, "#")
		if !hasID || !optionalService(name) {
			continue
		}
		if !seenMarkers {
			scanner := tltext.New(mt)
			for {
				value, n, ok := scanner.Next()
				if !ok {
					break
				}
				if value == "---functions---" || value == "---types---" {
					shifts = append(shifts, shift{n, scanner.Line(), value + "\n"})
				}
			}
			if e := scanner.Err(); e != nil {
				return nil, fmt.Errorf("%w: %w", ErrParse, e)
			}
			seenMarkers = true
		}
		for markerIndex < len(shifts) && shifts[markerIndex].end < lineNumber {
			section = shifts[markerIndex].marker
			markerIndex++
		}
		if markerIndex < len(shifts) && shifts[markerIndex].start <= lineNumber {
			continue
		}
		ds, e := ParseString(section + line)
		if e != nil || len(ds) != 1 {
			return nil, fmt.Errorf("%w: malformed commented service %s", ErrParse, name)
		}
		comments = append(comments, ds[0])
	}
	for _, d := range overlay {
		found := false
		for _, actual := range base {
			if actual.Name != d.Name && actual.Constructor != d.Constructor {
				continue
			}
			if !sameWire(actual, d) {
				return nil, fmt.Errorf("%w: incompatible active wire declaration %s/%s", ErrParse, actual.Name, d.Name)
			}
			found = true
		}
		commented := false
		for _, actual := range comments {
			if actual.Name != d.Name {
				continue
			}
			if !sameWire(actual, d) {
				return nil, fmt.Errorf("%w: incompatible commented wire declaration %s", ErrParse, d.Name)
			}
			commented = true
		}
		if !found && (!optionalService(d.Name) || commented) {
			base = append(base, d)
		}
	}
	return base, nil
}

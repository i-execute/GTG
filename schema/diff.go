package schema

import (
	"fmt"
	"sort"

	"github.com/i-execute/GTG/tl"
)

type NameChange struct {
	Name string
	From uint32
	To   uint32
}

type DiffReport struct {
	CacheLayer   int
	BuiltinLayer int
	Added        []NameChange
	Removed      []NameChange
	Changed      []NameChange
}

func (x DiffReport) Summary() string {
	return fmt.Sprintf("layer cache=%d builtin=%d added=%d removed=%d changed=%d",
		x.CacheLayer, x.BuiltinLayer, len(x.Added), len(x.Removed), len(x.Changed))
}

func (x DiffReport) Examples(limit int) []string {
	lines := make([]string, 0, len(x.Added)+len(x.Removed)+len(x.Changed))
	appendExamples := func(prefix string, items []NameChange) {
		for index, item := range items {
			if index >= limit {
				lines = append(lines, fmt.Sprintf("  %s: ...", prefix))
				return
			}
			switch prefix {
			case "added":
				lines = append(lines, fmt.Sprintf("  added %s#%08x", item.Name, item.To))
			case "removed":
				lines = append(lines, fmt.Sprintf("  removed %s#%08x", item.Name, item.From))
			default:
				if item.From == item.To {
					lines = append(lines, fmt.Sprintf("  changed %s#%08x (signature)", item.Name, item.To))
				} else {
					lines = append(lines, fmt.Sprintf("  changed %s#%08x -> #%08x", item.Name, item.From, item.To))
				}
			}
		}
	}
	appendExamples("added", x.Added)
	appendExamples("removed", x.Removed)
	appendExamples("changed", x.Changed)
	return lines
}

func DiffSchemas(cache, builtin *tl.Schema) DiffReport {
	report := DiffReport{}
	if cache == nil || builtin == nil {
		return report
	}
	for _, name := range cache.Names() {
		declaration, _ := cache.Header(name)
		previous, ok := builtin.Header(name)
		if !ok {
			report.Added = append(report.Added, NameChange{Name: declaration.Name, To: declaration.Constructor})
			continue
		}
		if !cache.SameDeclaration(name, builtin) {
			report.Changed = append(report.Changed, NameChange{Name: declaration.Name, From: previous.Constructor, To: declaration.Constructor})
		}
	}
	for _, name := range builtin.Names() {
		if _, ok := cache.Header(name); !ok {
			declaration, _ := builtin.Header(name)
			report.Removed = append(report.Removed, NameChange{Name: name, From: declaration.Constructor})
		}
	}
	sortChanges(report.Added)
	sortChanges(report.Removed)
	sortChanges(report.Changed)
	return report
}

func sortChanges(items []NameChange) {
	sort.Slice(items, func(left, right int) bool {
		return items[left].Name < items[right].Name
	})
}

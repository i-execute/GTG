package main

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

type unionRule struct {
	name                      string
	keys, known, truth        []string
	tagKey, tagValue, tagType string
}

func writeUnionSelection(b *strings.Builder, union unionSpec, spec specification) {
	byName := make(map[string]typeSpec, len(spec.Types))
	for _, t := range spec.Types {
		byName[t.Name] = t
	}
	type tag struct{ key, value, typ string }
	groups := map[tag][]unionRule{}
	var tags []tag
	for _, n := range union.Variants {
		var rule unionRule
		rule.name = goName(n)
		for _, f := range byName[n].Fields {
			rule.known = append(rule.known, f.Name)
			if f.Optional {
				continue
			}
			rule.keys = append(rule.keys, f.Name)
			if f.Type == "True" {
				rule.truth = append(rule.truth, f.Name)
			}
			if f.Variant != "" && (f.Type == "String" || (f.Type == "Integer" && (f.Variant == "0" || f.Variant == ">0"))) {
				rule.tagKey, rule.tagValue, rule.tagType = f.Name, f.Variant, f.Type
			}
		}
		t := tag{rule.tagKey, rule.tagValue, rule.tagType}
		if _, ok := groups[t]; !ok {
			tags = append(tags, t)
		}
		groups[t] = append(groups[t], rule)
	}
	sort.SliceStable(tags, func(i, j int) bool { return tags[i].key != "" && tags[j].key == "" })
	name := goName(union.Name)
	for _, t := range tags {
		rules := groups[t]
		if t.key != "" {
			if t.typ == "Integer" {
				op := " == 0"
				if t.value == ">0" {
					op = " > 0"
				}
				fmt.Fprintf(b, "if token,ok:=value.Int64(%q);ok && token%s {\n", t.key, op)
			} else {
				fmt.Fprintf(b, "if token,ok:=value.String(%q);ok && token == %q {\n", t.key, t.value)
			}
		}
		if len(rules) == 1 && t.key != "" {
			fmt.Fprintf(b, "return decode%s%s(value)\n", name, rules[0].name)
		} else {
			b.WriteString("switch selectUnionShape(value")
			for _, r := range rules {
				deny := []string{}
				for _, other := range rules {
					for _, k := range other.keys {
						if !slices.Contains(r.known, k) && !slices.Contains(deny, k) {
							deny = append(deny, k)
						}
					}
				}
				sort.Strings(deny)
				b.WriteString(", unionShape{")
				for i, group := range [][]string{r.keys, deny, r.truth} {
					if i > 0 {
						b.WriteByte(',')
					}
					b.WriteString("[]string{")
					for _, k := range group {
						if k != t.key {
							fmt.Fprintf(b, "%q,", k)
						}
					}
					b.WriteByte('}')
				}
				b.WriteByte('}')
			}
			b.WriteString(") {\n")
			for i, r := range rules {
				fmt.Fprintf(b, "case %d: return decode%s%s(value)\n", i, name, r.name)
			}
			b.WriteString("}\n")
		}
		if t.key != "" {
			b.WriteString("}\n")
		}
	}
}

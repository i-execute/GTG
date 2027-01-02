package schema

import (
	"hash/crc32"
	"strings"
	"unicode"

	"github.com/i-execute/GTG/internal/tltext"
)

var typePunctuation = strings.NewReplacer("<", " ", ">", "")

func canonicalType(raw string) string {
	raw = strings.TrimSpace(raw)
	if len(raw) > 1 && raw[0] == '[' && raw[len(raw)-1] == ']' {
		return "Vector " + typePunctuation.Replace(strings.TrimSpace(raw[1:len(raw)-1]))
	}
	if !strings.ContainsAny(raw, "<>") {
		return raw
	}
	return typePunctuation.Replace(raw)
}

func canonicalDeclaration(line string) (string, uint32, bool) {
	line, _, _ = strings.Cut(line, "//")
	line = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(line), ";"))
	hash := strings.Index(line, "#")
	equal := strings.Index(line, "=")
	if hash < 0 || equal < 0 || equal < hash {
		return "", 0, false
	}
	rest := line[hash+1 : equal]
	space := strings.IndexFunc(rest, unicode.IsSpace)
	idText := rest
	fieldsText := ""
	if space >= 0 {
		idText = rest[:space]
		fieldsText = strings.TrimSpace(rest[space:])
	}
	if len(idText) == 0 || len(idText) > 8 {
		return "", 0, false
	}
	var id uint32
	for _, digit := range idText {
		value := byte(0)
		switch {
		case digit >= '0' && digit <= '9':
			value = byte(digit - '0')
		case digit >= 'a' && digit <= 'f':
			value = byte(digit-'a') + 10
		case digit >= 'A' && digit <= 'F':
			value = byte(digit-'A') + 10
		default:
			return "", 0, false
		}
		id = id<<4 | uint32(value)
	}
	name := line[:hash]
	result := strings.TrimSpace(line[equal+1:])
	var builder strings.Builder
	builder.Grow(len(line))
	builder.WriteString(name)
	if fieldsText != "" {
		for field := range strings.FieldsSeq(fieldsText) {
			if strings.HasPrefix(field, "{") && strings.HasSuffix(field, "}") {
				field = field[1 : len(field)-1]
			}
			label, typ, typed := strings.Cut(field, ":")
			if typed && strings.HasSuffix(typ, "?true") {
				continue
			}
			builder.WriteByte(' ')
			if typed {
				builder.WriteString(label)
				builder.WriteByte(':')
				if typ == "bytes" {
					typ = "string"
				} else if before, ok := strings.CutSuffix(typ, "?bytes"); ok {
					builder.WriteString(before)
					typ = "?string"
				}
				builder.WriteString(canonicalType(typ))
			} else {
				builder.WriteString(field)
			}
		}
	}
	builder.WriteString(" = ")
	builder.WriteString(canonicalType(result))
	return builder.String(), id, true
}

type CRCReport struct {
	Total    int
	Matches  int
	Mismatch int
}

func (x CRCReport) Ratio() float64 {
	if x.Total == 0 {
		return 0
	}
	return float64(x.Matches) / float64(x.Total)
}

func CheckCRC(sources ...[]byte) CRCReport {
	var report CRCReport
	for _, source := range sources {
		statements := tltext.New(string(source))
		for {
			line, _, ok := statements.Next()
			if !ok {
				break
			}
			canonical, id, ok := canonicalDeclaration(line)
			matched := ok && crc32.ChecksumIEEE([]byte(canonical)) == id
			if !matched {
				if compact := tltext.CompactTypePunctuation(line); compact != line {
					canonical, id, ok = canonicalDeclaration(compact)
					matched = ok && crc32.ChecksumIEEE([]byte(canonical)) == id
				}
			}
			if ok {
				report.Total++
			}
			if matched {
				report.Matches++
			}
		}
		if statements.Err() != nil {
			report.Total++
		}
	}
	report.Mismatch = report.Total - report.Matches
	return report
}

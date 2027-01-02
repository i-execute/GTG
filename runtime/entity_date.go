package runtime

import (
	"math"
	"strings"

	"github.com/i-execute/GTG/tl"
)

var dateTimeParts = [...]struct {
	char  byte
	field string
	group byte
}{
	{'w', "day_of_week", 1}, {'d', "short_date", 2}, {'D', "long_date", 2},
	{'t', "short_time", 3}, {'T', "long_time", 3},
}

func dateTimeOptions(format string) (map[string]any, bool) {
	out := make(map[string]any, 5)
	if format == "r" {
		out["relative"] = true
		return out, true
	}
	var prev byte
	for i := 0; i < len(format); i++ {
		ok := false
		for _, p := range dateTimeParts {
			if p.char == format[i] && p.group > prev {
				out[p.field], prev, ok = true, p.group, true
				break
			}
		}
		if !ok {
			return nil, false
		}
	}
	return out, true
}

func decodeDateTime(item tl.Dynamic) (string, bool) {
	var b strings.Builder
	var prev byte
	for _, p := range dateTimeParts {
		if dynamicBool(item.Fields[p.field]) {
			if prev == p.group {
				return "", false
			}
			prev = p.group
			b.WriteByte(p.char)
		}
	}
	if dynamicBool(item.Fields["relative"]) {
		return "r", b.Len() == 0
	}
	return b.String(), true
}

func dateTimeTL(value Entity, offset, length int32) (tl.Dynamic, bool) {
	if value.UnixTime == nil || *value.UnixTime < math.MinInt32 || *value.UnixTime > math.MaxInt32 {
		return tl.Dynamic{}, false
	}
	f, ok := dateTimeOptions(value.DateTimeFormat)
	if !ok {
		return tl.Dynamic{}, false
	}
	f["offset"], f["length"], f["date"] = offset, length, int32(*value.UnixTime)
	return tl.Dynamic{Name: "messageEntityFormattedDate", Fields: f}, true
}

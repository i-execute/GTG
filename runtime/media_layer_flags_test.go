package runtime

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func shiftedMediaSchema(t *testing.T, name string, changes map[string]int) *tl.Schema {
	t.Helper()
	ds := schema.Builtin().Declarations()
	for i, d := range ds {
		if d.Name != name {
			continue
		}
		var fields []tl.Field
		for _, f := range d.Fields {
			if n, ok := changes[f.Name]; ok {
				if n < 0 {
					continue
				}
				_, typ, ok := strings.Cut(f.Type, "?")
				if !ok {
					t.Fatal(f)
				}
				f.Type = "flags." + strconv.Itoa(n) + "?" + typ
				f.Flag = n
			}
			fields = append(fields, f)
		}
		ds[i].Fields = fields
	}
	s, e := tl.Build(ds)
	if e != nil {
		t.Fatal(e)
	}
	return s
}

func TestActiveSchemaCannotStripRetainedMediaFlags(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		fld   string
		src   tl.Dynamic
	}{
		{"view-once photo", "inputMediaPhoto", "ttl_seconds", retainedValue(t, "messageMediaPhoto", map[string]any{"photo": retainedPhoto(t), "ttl_seconds": int32(2147483647)})},
		{"spoiler", "inputMediaPhoto", "spoiler", retainedValue(t, "messageMediaPhoto", map[string]any{"photo": retainedPhoto(t), "spoiler": true})},
		{"live clip", "inputMediaPhoto", "video", retainedValue(t, "messageMediaPhoto", map[string]any{"photo": retainedPhoto(t), "live_photo": true, "video": retainedMovie(t)})},
		{"video cover", "inputMediaDocument", "video_cover", retainedValue(t, "messageMediaDocument", map[string]any{"document": retainedMovie(t), "video_cover": retainedPhoto(t)})},
		{"timestamp", "inputMediaDocument", "video_timestamp", retainedValue(t, "messageMediaDocument", map[string]any{"document": retainedMovie(t), "video_timestamp": int32(7)})},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := retainedMessage(t, tc.src, false)
			s := shiftedMediaSchema(t, tc.input, map[string]int{tc.fld: -1})
			if got, e := InputMediaFromMessageWithSchema(m, s); !errors.Is(e, ErrInputMedia) {
				b, ee := s.Encode(got)
				if ee != nil {
					t.Fatalf("builder returned unrepresentable media: %v", ee)
				}
				w, _, _ := s.Decode(b)
				t.Fatalf("named media attribute %s disappeared from encoded request: %+v", tc.fld, w)
			}
		})
	}
}

func TestActiveSchemaMovesFlagsWithoutOldBitsOnWire(t *testing.T) {
	m := retainedMessage(t, retainedValue(t, "messageMediaPhoto", map[string]any{"photo": retainedPhoto(t), "ttl_seconds": int32(9), "spoiler": true}), false)
	s := shiftedMediaSchema(t, "inputMediaPhoto", map[string]int{"ttl_seconds": 12, "spoiler": 29})
	req, e := InputMediaFromMessageWithSchema(m, s)
	if e != nil {
		t.Fatal(e)
	}
	b, e := s.Encode(req)
	if e != nil {
		t.Fatal(e)
	}
	w, u, e := s.Decode(b)
	if e != nil || u != nil || w.Fields["flags"] != int32(1<<12|1<<29) || w.Fields["ttl_seconds"] != int32(9) || w.Fields["spoiler"] != true {
		t.Fatal(w, u, e)
	}
}

func TestRetainedFlagsCanMoveToSecondSchemaWord(t *testing.T) {
	ds := schema.Builtin().Declarations()
	for i, d := range ds {
		if d.Name != "inputMediaPhoto" {
			continue
		}
		fields := []tl.Field{{Name: "options2", Type: "#", Flag: -1}}
		for _, f := range d.Fields {
			if f.Name == "ttl_seconds" {
				f.Type = "options2.31?int"
				f.Flag = 31
			}
			fields = append(fields, f)
		}
		ds[i].Fields = fields
	}
	s, e := tl.Build(ds)
	if e != nil {
		t.Fatal(e)
	}
	m := retainedMessage(t, retainedValue(t, "messageMediaPhoto", map[string]any{"photo": retainedPhoto(t), "ttl_seconds": int32(2147483647), "spoiler": true}), false)
	req, e := InputMediaFromMessageWithSchema(m, s)
	if e != nil {
		t.Fatal(e)
	}
	b, e := s.Encode(req)
	if e != nil {
		t.Fatal(e)
	}
	msg, u, e := s.Decode(b)
	if e != nil || u != nil || msg.Fields["flags"] != int32(2) || msg.Fields["options2"] != int32(-2147483648) || msg.Fields["ttl_seconds"] != int32(2147483647) {
		t.Fatal(msg, u, e)
	}
}

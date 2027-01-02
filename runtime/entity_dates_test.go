package runtime

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func TestDateTimeEntityCrossesBothTransports(t *testing.T) {
	formats := []string{"", "r"}
	for _, w := range []string{"", "w"} {
		for _, d := range []string{"", "d", "D"} {
			for _, tm := range []string{"", "t", "T"} {
				if w+d+tm != "" {
					formats = append(formats, w+d+tm)
				}
			}
		}
	}
	for _, f := range formats {
		t.Run("fmt_"+f, func(t *testing.T) {
			b := decodeBot(t, `{"message_id":1,"chat":{"id":2},"text":"A😀B","entities":[{"type":"date_time","offset":1,"length":2,"unix_time":0,"date_time_format":"`+f+`"}]}`)
			x, err := (FormattedText{Text: b.Text.String(), Entities: b.Entities}).MTProtoEntities()
			if err != nil || len(x) != 1 {
				t.Fatal(x, err)
			}
			out := retainedWire(t, x[0])
			if out.Name != "messageEntityFormattedDate" || out.Fields["date"] != int32(0) {
				t.Fatal(out)
			}
			bits := map[byte]string{'r': "relative", 'w': "day_of_week", 'd': "short_date", 'D': "long_date", 't': "short_time", 'T': "long_time"}
			for k, v := range bits {
				if dynamicBool(out.Fields[v]) != strings.ContainsRune(f, rune(k)) {
					t.Fatalf("%s, got %+v", f, out)
				}
			}
			ents := decodeMTProtoEntities([]any{out})
			v, err := (FormattedText{Text: b.Text.String(), Entities: ents}).entityParams()
			if err != nil {
				t.Fatal(err)
			}
			wire, _ := json.Marshal(v)
			var objs []struct {
				Type   string
				Time   *int64 `json:"unix_time"`
				Format string `json:"date_time_format"`
			}
			if err := json.Unmarshal(wire, &objs); err != nil || len(objs) != 1 || objs[0].Type != "date_time" || objs[0].Time == nil || *objs[0].Time != 0 || objs[0].Format != f {
				t.Fatalf("%s: %s (%v)", f, wire, err)
			}
		})
	}
	for _, s := range []string{"wtt", "Dw", "rD", "x"} {
		b := decodeBot(t, `{"message_id":1,"chat":{"id":2},"text":"A","entities":[{"type":"date_time","offset":0,"length":1,"unix_time":5,"date_time_format":"`+s+`"}]}`)
		if _, err := (FormattedText{Text: "A", Entities: b.Entities}).MTProtoEntities(); !errors.Is(err, ErrFormat) {
			t.Fatal(s, err)
		}
	}
}

func TestBankCardAndTonEntityTypesRoundTrip(t *testing.T) {
	for n, k := range map[string]string{"messageEntityBankCard": "bank_card_number", "messageEntityTonAddress": "ton_address"} {
		src := retainedWire(t, tl.Dynamic{Name: n, Fields: map[string]any{"offset": int32(1), "length": int32(2)}})
		es := decodeMTProtoEntities([]any{src})
		if len(es) != 1 || es[0].Type != k {
			t.Fatal(n, es)
		}
		out, err := (FormattedText{Text: "A😀", Entities: es}).MTProtoEntities()
		if err != nil || len(out) != 1 || out[0].Name != n {
			t.Fatal(n, out, err)
		}
	}
}

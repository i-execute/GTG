package botapi

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestRichTextPrimitiveAndSequence(t *testing.T) {
	cases := []string{`"plain"`, `""`, `[]`, `["plain",["",{"type":"future","key":"v"}],{"type":"bold","text":"clear"}]`, `{"type":"bold","text":["one","two"]}`}
	for _, raw := range cases {
		v, e := DecodeRichTextJSON(json.RawMessage(raw))
		if e != nil {
			t.Fatalf("%s: %v", raw, e)
		}
		out, e := json.Marshal(v)
		if e != nil {
			t.Fatal(e)
		}
		var a, b any
		if json.Unmarshal([]byte(raw), &a) != nil || json.Unmarshal(out, &b) != nil || !reflect.DeepEqual(a, b) {
			t.Fatalf("%s != %s", raw, out)
		}
	}
	v, e := DecodeRichTextJSON(json.RawMessage(`{"type":"bold","text":"запись"}`))
	bold, ok := v.(RichTextBold)
	if e != nil || !ok || bold.Text != RichTextString("запись") {
		t.Fatalf("%#v %v", v, e)
	}
	var sequence RichTextSequence
	if e := json.Unmarshal([]byte(`["text",{"type":"bold","text":"child"}]`), &sequence); e != nil || len(sequence) != 2 || sequence[0] != RichTextString("text") {
		t.Fatalf("%#v %v", sequence, e)
	}
	for _, raw := range []string{"1", "true", "[null]", "[3]", `"x" "y"`, "", "[", strings.Repeat("[", 257) + `"ok"` + strings.Repeat("]", 257)} {
		if _, e := DecodeRichTextJSON(json.RawMessage(raw)); e == nil {
			t.Fatalf("accepted %q", raw)
		}
	}
}

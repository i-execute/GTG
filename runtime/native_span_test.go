package runtime

import (
	"errors"
	"testing"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func TestNativeDiffReplaceRetainsOldTextOnWire(t *testing.T) {
	raw := tl.Dynamic{Name: "messageEntityDiffReplace", Fields: map[string]any{"offset": int32(1), "length": int32(2), "old_text": "before"}}
	msg := activePhoto()
	msg.Caption = telegramText("A😀B")
	msg.CaptionEntities = decodeMTProtoEntities([]any{raw})
	raw.Fields["old_text"] = "changed"
	q, e := BuildSendMediaRequestWithSchema(tl.Dynamic{Name: "inputPeerSelf"}, &msg, 99, nil, schema.Builtin())
	if e != nil {
		t.Fatal(e)
	}
	w := retainedWire(t, q)
	entity := w.Fields["entities"].([]any)[0].(tl.Dynamic)
	if entity.Name != "messageEntityDiffReplace" || entity.Fields["old_text"] != "before" || entity.Fields["length"] != int32(2) {
		t.Fatal(entity)
	}
	if _, e := (FormattedText{Text: msg.Caption.String(), Entities: msg.CaptionEntities}).entityParams(); !errors.Is(e, ErrFormat) {
		t.Fatal("native-only diff entity invented an HTTP mapping", e)
	}
}

func TestRuntimeCarriesUnseenConstructorAndExtraFieldWithoutRebuild(t *testing.T) {
	ds := schema.Builtin().Declarations()
	for i, d := range ds {
		if d.Name == "messageEntityBold" {
			ds[i].Fields = append(ds[i].Fields, tl.Field{Name: "style_token", Type: "bytes", Flag: -1})
			break
		}
	}
	ds = append(ds, tl.Declaration{Name: "messageEntityRubyFixture", Constructor: 0xee01b8d4, Result: "MessageEntity", Fields: []tl.Field{{Name: "offset", Type: "int", Flag: -1}, {Name: "length", Type: "int", Flag: -1}, {Name: "reading", Type: "string", Flag: -1}, {Name: "metadata", Type: "bytes", Flag: -1}}})
	active, e := tl.Build(ds)
	if e != nil {
		t.Fatal(e)
	}
	for _, entity := range []tl.Dynamic{
		{Name: "messageEntityRubyFixture", Fields: map[string]any{"offset": int32(0), "length": int32(1), "reading": "文", "metadata": []byte{7}}},
		{Name: "messageEntityBold", Fields: map[string]any{"offset": int32(0), "length": int32(1), "style_token": []byte{9}}},
	} {
		wire, e := active.Encode(entity)
		if e != nil {
			t.Fatal(e)
		}
		decoded, u, e := active.Decode(wire)
		if e != nil || u != nil {
			t.Fatal(e, u)
		}
		spans := decodeMTProtoEntities([]any{decoded})
		if len(spans) != 1 {
			t.Fatal(spans)
		}
		for _, v := range decoded.Fields {
			if b, ok := v.([]byte); ok {
				b[0]++
			}
		}
		msg := activePhoto()
		msg.Caption = telegramText("文")
		msg.CaptionEntities = spans
		q, e := BuildSendMediaRequestWithSchema(tl.Dynamic{Name: "inputPeerSelf"}, &msg, 7, nil, active)
		if e != nil {
			t.Fatal(e)
		}
		got, e := active.Encode(q.Fields["entities"].([]any)[0].(tl.Dynamic))
		if e != nil || string(got) != string(wire) {
			t.Fatalf("%s changed: %x %x %v", entity.Name, got, wire, e)
		}
		if _, e = BuildSendMediaRequestWithSchema(tl.Dynamic{Name: "inputPeerSelf"}, &msg, 7, nil, schema.Builtin()); !errors.Is(e, ErrInputMedia) {
			t.Fatal("stale schema accepted or silently lost the extension", e)
		}
	}
}

func TestNativeExtensionsAreOwnedAndCannotChangeTheirKind(t *testing.T) {
	item := tl.Dynamic{Name: "messageEntityAbsentFixture", Fields: map[string]any{"offset": int32(0), "length": int32(2), "extra": map[string]any{"bin": []byte{6}}}}
	span := decodeMTProtoEntities([]any{item})[0]
	item.Fields["extra"].(map[string]any)["bin"].([]byte)[0] = 5
	n, first, ok := span.NativeExtensions()
	if !ok || n != item.Name || first["extra"].(map[string]any)["bin"].([]byte)[0] != 6 {
		t.Fatal(n, first, ok)
	}
	first["extra"].(map[string]any)["bin"].([]byte)[0] = 4
	_, second, _ := span.NativeExtensions()
	if second["extra"].(map[string]any)["bin"].([]byte)[0] != 6 {
		t.Fatal(second)
	}
	span.Type = "italic"
	if _, e := (FormattedText{Text: "ab", Entities: []Entity{span}}).MTProtoEntities(); !errors.Is(e, ErrFormat) {
		t.Fatal(e)
	}
}
func TestNativeExtrasCannotBypassMentionResolution(t *testing.T) {
	raw := tl.Dynamic{Name: "messageEntityMentionName", Fields: map[string]any{"offset": int32(0), "length": int32(1), "user_id": int64(44), "future_data": "new"}}
	msg := activePhoto()
	msg.Caption = telegramText("A")
	msg.CaptionEntities = decodeMTProtoEntities([]any{raw})
	if _, e := BuildSendMediaRequestWithSchema(tl.Dynamic{Name: "inputPeerSelf"}, &msg, 8, nil, nil); !errors.Is(e, ErrFormat) {
		t.Fatal(e)
	}
}

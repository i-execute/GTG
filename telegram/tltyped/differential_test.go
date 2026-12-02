package tltyped

import (
	"bytes"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func TestDynamicTypedDifferentialBytes(t *testing.T) {
	registry := testRegistry(t, Limits{})
	schema, err := tl.Build([]tl.Declaration{
		{Name: "vector", Constructor: vectorConstructor, Result: "Vector t"},
		{Name: "sample.nested", Constructor: 0x11111111, Result: "SampleNested", Fields: []tl.Field{{Name: "value", Type: "long", Flag: -1}}},
		{Name: "sample.value", Constructor: 0x22222222, Result: "SampleValue", Fields: []tl.Field{{Name: "flags", Type: "#", Flag: -1}, {Name: "text", Type: "flags.0?string", Flag: 0}, {Name: "data", Type: "bytes", Flag: -1}, {Name: "token", Type: "int128", Flag: -1}, {Name: "values", Type: "Vector<int>", Flag: -1}, {Name: "child", Type: "SampleNested", Flag: -1}, {Name: "ready", Type: "flags.1?true", Flag: 1}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	text := String("differential")
	var token Int128
	for index := range token {
		token[index] = byte(15 - index)
	}
	typedValue := &sampleValue{Text: &text, Data: Bytes{2, 4, 6}, Token: token, Values: []int32{-1, 0, 1}, Child: &sampleNested{Value: 17}, Ready: true}
	typedBytes, err := registry.EncodeAppend(make([]byte, 0, 128), typedValue)
	if err != nil {
		t.Fatal(err)
	}
	dynamicValue := tl.Dynamic{Name: "sample.value", Fields: map[string]any{
		"flags":  int32(0),
		"text":   "differential",
		"data":   []byte{2, 4, 6},
		"token":  token[:],
		"values": []any{int32(-1), int32(0), int32(1)},
		"child":  tl.Dynamic{Name: "sample.nested", Fields: map[string]any{"value": int64(17)}},
		"ready":  true,
	}}
	dynamicBytes, err := schema.Encode(dynamicValue)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(typedBytes, dynamicBytes) {
		t.Fatalf("typed=%x dynamic=%x", typedBytes, dynamicBytes)
	}
	converted, err := registry.FromDynamic(dynamicValue)
	if err != nil {
		t.Fatal(err)
	}
	returned, err := registry.ToDynamic(converted)
	if err != nil {
		t.Fatal(err)
	}
	if returned.Name != dynamicValue.Name {
		t.Fatalf("name = %q", returned.Name)
	}
}

func TestTypedRoundTripFieldForms(t *testing.T) {
	registry := testRegistry(t, Limits{})
	values := []*sampleValue{
		{Data: Bytes{}, Values: []int32{}, Child: &sampleNested{}},
		{Data: Bytes{1}, Values: []int32{1}, Child: &sampleNested{Value: -1}},
	}
	for index, value := range values {
		if index == 1 {
			text := String("present")
			value.Text = &text
			value.Ready = true
		}
		first, err := registry.EncodeAppend(make([]byte, 0, 128), value)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := registry.DecodeOwned(first)
		if err != nil {
			t.Fatal(err)
		}
		second, err := registry.EncodeAppend(make([]byte, 0, len(first)), decoded)
		if err != nil || !bytes.Equal(first, second) {
			t.Fatalf("form %d err=%v first=%x second=%x", index, err, first, second)
		}
	}
}

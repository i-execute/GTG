package tl

import "testing"

func methodTestSchema(t *testing.T) *Schema {
	t.Helper()
	schema, err := Build([]Declaration{
		{Name: "vector", Constructor: 0x1cb5c415, Result: "Vector t"},
		{Name: "doThing", Constructor: 0x30303030, Result: "X", Function: true, Fields: []Field{
			{Name: "flags", Type: "#", Flag: -1},
			{Name: "peer", Type: "int", Flag: -1},
			{Name: "note", Type: "flags.0?string", Flag: 0},
		}},
		{Name: "plain", Constructor: 0x40404040, Result: "X", Fields: []Field{{Name: "value", Type: "int", Flag: -1}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return schema
}

func TestBuildMethodByName(t *testing.T) {
	schema := methodTestSchema(t)
	value, err := schema.BuildMethod("doThing", map[string]any{"peer": int32(5), "note": "hi"})
	if err != nil {
		t.Fatal(err)
	}
	if value.Name != "doThing" {
		t.Fatalf("name: %s", value.Name)
	}
	if _, err := schema.Encode(value); err != nil {
		t.Fatalf("encode: %v", err)
	}
	if _, err := schema.BuildMethod("doThing", map[string]any{"note": "hi"}); err == nil {
		t.Fatal("missing fields accepted")
	}
	if _, err := schema.BuildMethod("plain", map[string]any{"value": int32(1)}); err == nil {
		t.Fatal("constructor accepted as method")
	}
	if _, err := schema.BuildMethod("no.such.method", map[string]any{}); err == nil {
		t.Fatal("unknown method accepted")
	}
}

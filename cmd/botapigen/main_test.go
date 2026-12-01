package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestParseAndRender(t *testing.T) {
	input := []byte(`<html><body><h4><a name="revision"></a>Revision</h4><h4><a name="sampletype"></a>SampleType</h4><table><tr><th>Field</th><th>Type</th><th>Description</th></tr><tr><td>value</td><td>String</td><td>Optional.</td></tr></table><h4><a name="sampleMethod"></a>sampleMethod</h4><table><tr><th>Parameter</th><th>Type</th><th>Description</th></tr><tr><td>item</td><td>Integer</td><td>Required.</td></tr></table></body></html>`)
	spec, err := parse(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(spec.Types) != 1 || len(spec.Methods) != 1 || !spec.Types[0].Fields[0].Optional {
		t.Fatalf("spec = %#v", spec)
	}
	first, err := render(spec)
	if err != nil {
		t.Fatal(err)
	}
	second, err := render(spec)
	if err != nil || !bytes.Equal(first, second) {
		t.Fatal("render is not deterministic")
	}
}

func TestLockedCatalog(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "botapi", "spec.json"))
	if err != nil {
		t.Fatal(err)
	}
	var spec specification
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	generated, err := render(spec)
	if err != nil {
		t.Fatal(err)
	}
	locked, err := os.ReadFile(filepath.Join("..", "..", "botapi", "catalog_generated.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(generated, locked) {
		t.Fatal("generated catalog differs from locked specification")
	}
}

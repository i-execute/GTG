package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/i-execute/GTG/internal/botdocs"
)

func TestParseAndRender(t *testing.T) {
	input := []byte(`<html><body><h4><a name="revision"></a>Revision</h4><h4><a name="sampletype"></a>SampleType</h4><table><tr><th>Field</th><th>Type</th><th>Description</th></tr><tr><td>value</td><td>String</td><td>Optional.</td></tr></table><h4><a name="sampleMethod"></a>sampleMethod</h4><table><tr><th>Parameter</th><th>Type</th><th>Required</th><th>Description</th></tr><tr><td>item</td><td>Integer</td><td>Yes</td><td>Required.</td></tr></table></body></html>`)
	spec, err := botdocs.Parse(input)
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

func TestFrozenOfficialHTML(t *testing.T) {
	file, err := os.Open(filepath.Join("..", "..", "botapi", "source.html.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(reader)
	closeErr := reader.Close()
	if err != nil || closeErr != nil {
		t.Fatal(err)
	}
	spec, err := botdocs.Parse(body)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"InputMedia", "ChatMember", "ReactionType", "BotCommandScope", "MenuButton", "MessageOrigin", "ChatBoostSource", "PassportElementError", "InlineQueryResult", "InputMessageContent"} {
		found := false
		for _, value := range spec.Types {
			if value.Name == name && len(value.Variants) > 1 {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing union %s", name)
		}
	}
}

func TestParseRejectsStructuralMutations(t *testing.T) {
	base := []byte(`<html><body><h4><a name="revision"></a>Revision</h4><h4><a name="sampletype"></a>SampleType</h4><table><tr><th>Field</th><th>Type</th><th>Description</th></tr><tr><td>value</td><td>String</td><td>Optional.</td></tr></table><h4><a name="sampleMethod"></a>sampleMethod</h4><table><tr><th>Parameter</th><th>Type</th><th>Required</th><th>Description</th></tr><tr><td>item</td><td>Integer</td><td>Yes</td><td>Required.</td></tr></table></body></html>`)
	for _, mutation := range [][]byte{
		bytes.Replace(base, []byte("<th>Required</th>"), nil, 1),
		bytes.Replace(base, []byte("<td>item</td>"), []byte("<td></td>"), 1),
	} {
		if _, err := botdocs.Parse(mutation); err == nil {
			t.Fatal("parse accepted structural mutation")
		}
	}
}

func TestUpdateSpecDoesNotReplaceOnParserFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "spec.json")
	snapshot := filepath.Join(t.TempDir(), "source.html.gz")
	original := []byte("locked")
	if err := os.WriteFile(path, original, 0o644); err != nil {
		t.Fatal(err)
	}
	input := []byte(`<html><body><h4><a name="revision"></a>Revision</h4><h4><a name="sampletype"></a>SampleType</h4><table><tr><th>Field</th><th>Type</th></tr><tr><td>value</td><td>String</td></tr></table></body></html>`)
	if err := updateSpec(path, snapshot, input); err == nil {
		t.Fatal("update accepted malformed specification")
	}
	actual, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(actual, original) {
		t.Fatal("parser failure changed locked specification")
	}
	if _, err := os.Stat(snapshot); !os.IsNotExist(err) {
		t.Fatal("parser failure wrote a source snapshot")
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

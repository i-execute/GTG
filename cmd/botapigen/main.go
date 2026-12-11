package main

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/i-execute/GTG/internal/botdocs"
)

type fieldSpec = botdocs.FieldSpec
type typeSpec = botdocs.TypeSpec
type methodSpec = botdocs.MethodSpec
type specification = botdocs.Spec

const sourceURL = botdocs.SourceURL

func main() {
	var fetch bool
	var input string
	var output string
	var generated string
	var snapshot string
	flag.BoolVar(&fetch, "fetch", false, "")
	flag.StringVar(&input, "input", "botapi/spec.json", "")
	flag.StringVar(&output, "output", "botapi/spec.json", "")
	flag.StringVar(&generated, "generated", "botapi/catalog_generated.go", "")
	flag.StringVar(&snapshot, "snapshot", "botapi/source.html.gz", "")
	flag.Parse()
	if fetch {
		if err := fetchSpec(output, snapshot); err != nil {
			fail(err)
		}
		input = output
	}
	data, err := os.ReadFile(input)
	if err != nil {
		fail(err)
	}
	var spec specification
	if err := json.Unmarshal(data, &spec); err != nil {
		fail(err)
	}
	if err := botdocs.Validate(spec); err != nil {
		fail(err)
	}
	generatedData, err := render(spec)
	if err != nil {
		fail(err)
	}
	if err := writeFile(generated, generatedData); err != nil {
		fail(err)
	}
	lock, err := json.MarshalIndent(struct {
		SourceURL string `json:"source_url"`
		Digest    string `json:"sha256"`
		Revision  string `json:"revision"`
	}{spec.SourceURL, spec.Digest, spec.Revision}, "", "  ")
	if err != nil {
		fail(err)
	}
	if err := writeFile(filepath.Join(filepath.Dir(generated), "botapi.lock.json"), append(lock, '\n')); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func fetchSpec(path, snapshot string) error {
	request, err := http.NewRequest(http.MethodGet, sourceURL, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", "GTG-botapi-generator/1.0")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return errors.New("bot api source status rejected")
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 16<<20))
	if err != nil {
		return err
	}
	return updateSpec(path, snapshot, body)
}

func updateSpec(path, snapshot string, body []byte) error {
	spec, err := botdocs.Parse(body)
	if err != nil {
		return err
	}
	if err := writeSnapshot(snapshot, body); err != nil {
		return err
	}
	data, err := json.MarshalIndent(spec, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(path, append(data, '\n'))
}

func writeSnapshot(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	temporary := path + ".tmp"
	file, err := os.OpenFile(temporary, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	writer := gzip.NewWriter(file)
	_, writeErr := writer.Write(data)
	closeErr := writer.Close()
	fileErr := file.Close()
	if writeErr != nil || closeErr != nil || fileErr != nil {
		_ = os.Remove(temporary)
		if writeErr != nil {
			return writeErr
		}
		if closeErr != nil {
			return closeErr
		}
		return fileErr
	}
	return os.Rename(temporary, path)
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	temporary := path + ".tmp"
	if err := os.WriteFile(temporary, data, 0o644); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}

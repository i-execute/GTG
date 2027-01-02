package main

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"time"

	"github.com/i-execute/GTG/internal/botdocs"
)

type fieldSpec = botdocs.FieldSpec
type typeSpec = botdocs.TypeSpec
type methodSpec = botdocs.MethodSpec
type specification = botdocs.Spec

const sourceURL = botdocs.SourceURL

func main() {
	var fetch, fromSnapshot bool
	var input string
	var output string
	var generated string
	var snapshot string
	flag.BoolVar(&fetch, "fetch", false, "fetch the official Bot API document")
	flag.BoolVar(&fromSnapshot, "from-snapshot", false, "parse the frozen local official HTML snapshot without network access")
	flag.StringVar(&input, "input", "botapi/spec.json", "")
	flag.StringVar(&output, "output", "botapi/spec.json", "")
	flag.StringVar(&generated, "generated", "botapi/catalog_generated.go", "")
	flag.StringVar(&snapshot, "snapshot", "botapi/source.html.gz", "")
	flag.Parse()
	if fetch && fromSnapshot {
		fail(errors.New("-fetch and -from-snapshot are mutually exclusive"))
	}
	if fromSnapshot {
		if err := parseSnapshot(snapshot, output); err != nil {
			fail(err)
		}
		input = output
	}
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
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	return fetchSpecWithClient(ctx, http.DefaultClient, path, snapshot)
}

func fetchSpecWithClient(ctx context.Context, client *http.Client, path, snapshot string) error {
	body, err := botdocs.Download(ctx, client, sourceURL)
	if err != nil {
		return err
	}
	return updateFetchedSpec(path, snapshot, body)
}

func snapshotSpec(snapshot string, parse func([]byte) (botdocs.Spec, error)) (botdocs.Spec, error) {
	f, err := os.Open(snapshot)
	if err != nil {
		return botdocs.Spec{}, err
	}
	defer f.Close()
	reader, err := gzip.NewReader(f)
	if err != nil {
		return botdocs.Spec{}, err
	}
	defer reader.Close()
	body, err := botdocs.ReadSource(reader)
	if err != nil {
		return botdocs.Spec{}, err
	}
	return parse(body)
}

func parseSnapshot(snapshot, path string) error {
	spec, err := snapshotSpec(snapshot, botdocs.ParseOfficialPage)
	if err != nil {
		return err
	}
	return writeSpec(path, spec)
}

func compareVerifiedCatalog(path, snapshot string, next botdocs.Spec, parse func([]byte) (botdocs.Spec, error)) (bool, error) {
	old, err := snapshotSpec(snapshot, parse)
	if err != nil {
		return false, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return false, nil
	}
	var stored botdocs.Spec
	if json.Unmarshal(raw, &stored) != nil || !reflect.DeepEqual(stored, old) {
		return false, nil
	}
	if err := botdocs.CheckRevision(next.Revision, old.Revision); err != nil {
		return false, err
	}
	next.Digest = old.Digest
	return reflect.DeepEqual(next, old), nil
}

func updateFetchedSpec(path, snapshot string, body []byte) error {
	return updateParsedSpec(path, snapshot, body, botdocs.ParseOfficialPage)
}

func updateSpec(path, snapshot string, body []byte) error {
	return updateParsedSpec(path, snapshot, body, botdocs.Parse)
}

func updateParsedSpec(path, snapshot string, body []byte, parse func([]byte) (botdocs.Spec, error)) error {
	spec, err := parse(body)
	if err != nil {
		return err
	}
	if same, err := compareVerifiedCatalog(path, snapshot, spec, parse); err != nil || same {
		return err
	}
	if err := writeSnapshot(snapshot, body); err != nil {
		return err
	}
	return writeSpec(path, spec)
}

func writeSpec(path string, spec botdocs.Spec) error {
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

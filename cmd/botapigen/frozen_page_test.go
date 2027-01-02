package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/i-execute/GTG/internal/botdocs"
)

func TestOfflineOfficialSnapshotRejectsPartialPageAndRepairsIt(t *testing.T) {
	f, err := os.Open("../../botapi/source.html.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer gz.Close()
	full, err := io.ReadAll(gz)
	if err != nil {
		t.Fatal(err)
	}
	n := bytes.LastIndex(full, []byte("</body>"))
	if n < 1 {
		t.Fatal("missing HTML envelope")
	}
	part := full[:n]
	partialSpec, err := botdocs.Parse(part)
	if err != nil {
		t.Fatalf("fixture no longer models tolerant HTML parsing: %v", err)
	}
	dir := t.TempDir()
	output := filepath.Join(dir, "spec.json")
	snapshot := filepath.Join(dir, "source.html.gz")
	if e := writeSnapshot(snapshot, part); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(output, []byte("existing"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := parseSnapshot(snapshot, output); e == nil {
		t.Fatal("truncated frozen document accepted")
	}
	if b, e := os.ReadFile(output); e != nil || string(b) != "existing" {
		t.Fatal("offline parse unexpectedly wrote output")
	}
	if e := writeSpec(output, partialSpec); e != nil {
		t.Fatal(e)
	}
	if e := updateFetchedSpec(output, snapshot, full); e != nil {
		t.Fatal(e)
	}
	if e := parseSnapshot(snapshot, output); e != nil {
		t.Fatal("verified network refresh did not repair stale partial pair", e)
	}
	verified, err := botdocs.ParseOfficialPage(full)
	if err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(output)
	if err != nil || !bytes.Contains(out, []byte(verified.Digest)) {
		t.Fatal("original official digest was not restored", err)
	}
}

package main

import (
	"bytes"
	"compress/gzip"
	"github.com/i-execute/GTG/internal/botdocs"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestFetchingOlderOfficialDatePreservesValidatedFiles(t *testing.T) {
	f, e := os.Open("../../botapi/source.html.gz")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	data, e := io.ReadAll(g)
	if e != nil {
		t.Fatal(e)
	}
	origin, e := snapshotSpec("../../botapi/source.html.gz", botdocs.ParseOfficialPage)
	if e != nil {
		t.Fatal(e)
	}
	date := func(value string) []byte { return bytes.Replace(data, []byte(origin.Revision), []byte(value), 1) }
	d := t.TempDir()
	spec, snap := filepath.Join(d, "spec.json"), filepath.Join(d, "source.html.gz")
	newer := date("July 11, 2025")
	if e = updateFetchedSpec(spec, snap, newer); e != nil {
		t.Fatal(e)
	}
	read := func(p string) []byte {
		v, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	a, b := read(spec), read(snap)
	if e = updateFetchedSpec(spec, snap, date("February 6, 2025")); e == nil {
		t.Fatal("generator accepted older official date")
	}
	if !bytes.Equal(a, read(spec)) || !bytes.Equal(b, read(snap)) {
		t.Fatal("stale refresh overwrote cache")
	}
	sameDay := bytes.Replace(newer, []byte("getGameHighScores"), []byte("getGameHighScoresX"), -1)
	sameDay = bytes.ReplaceAll(sameDay, []byte("getgamehighscores"), []byte("getgamehighscoresx"))
	if e = updateFetchedSpec(spec, snap, sameDay); e != nil {
		t.Fatal("same date edit failed", e)
	}
	if bytes.Equal(a, read(spec)) || bytes.Equal(b, read(snap)) {
		t.Fatal("same date edits were not refreshed")
	}
}

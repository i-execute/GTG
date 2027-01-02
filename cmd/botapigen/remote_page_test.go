package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestNetworkGeneratorRetainsBothFilesOnPartialHTTP200(t *testing.T) {
	f, err := os.Open("../../botapi/source.html.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	full, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	spec := filepath.Join(dir, "spec.json")
	snap := filepath.Join(dir, "source.html.gz")
	if err := updateFetchedSpec(spec, snap, full); err != nil {
		t.Fatal(err)
	}
	specBefore, err := os.ReadFile(spec)
	if err != nil {
		t.Fatal(err)
	}
	snapBefore, err := os.ReadFile(snap)
	if err != nil {
		t.Fatal(err)
	}
	cut := bytes.LastIndex(full, []byte(`<h4><a class="anchor" name="getgamehighscores"`))
	if cut < 0 {
		t.Fatal("missing fixture marker")
	}
	for _, bad := range [][]byte{full[:cut], append(append([]byte(nil), full[:cut]...), []byte("<!-- </body></html> -->")...), []byte("<html><body></body></html>")} {
		if err := updateFetchedSpec(spec, snap, bad); err == nil {
			t.Fatal("partial official response accepted")
		}
		got, err := os.ReadFile(spec)
		if err != nil || !bytes.Equal(got, specBefore) {
			t.Fatal("validated spec changed")
		}
		got, err = os.ReadFile(snap)
		if err != nil || !bytes.Equal(got, snapBefore) {
			t.Fatal("validated HTML changed")
		}
	}
}

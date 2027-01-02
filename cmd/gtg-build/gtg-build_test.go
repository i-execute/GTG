package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanDetectsPlantedMarkers(t *testing.T) {
	marker := "messages.sendMessage"
	fake := filepath.Join(t.TempDir(), "fake-binary")
	payload := []byte{0x7f, 'E', 'L', 'F', 0x00}
	payload = append(payload, []byte(marker)...)
	payload = append(payload, 0x00)
	if err := os.WriteFile(fake, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	found := scanBinary(fake, []string{marker}, 0)
	if len(found) != 1 || found[0] != marker {
		t.Fatalf("planted marker missed: %v", found)
	}
	t.Logf("planted-marker: detected")
}

func TestScanCleanSamplePasses(t *testing.T) {
	clean := filepath.Join(t.TempDir(), "clean-binary")
	if err := os.WriteFile(clean, []byte{0x7f, 'E', 'L', 'F', 0x02, 0x01, 0x01, 0x00}, 0o600); err != nil {
		t.Fatal(err)
	}
	found := scanBinary(clean, collectMarkers(true), 236)
	if len(found) != 0 {
		t.Fatalf("clean sample flagged: %v", found)
	}
	t.Logf("clean-sample: pass")
}

func TestScanIgnoresIdentifierEmbedding(t *testing.T) {
	file := filepath.Join(t.TempDir(), "embedded-binary")
	payload := []byte("xgithub.com/i-execute/GTGx")
	if err := os.WriteFile(file, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	found := scanBinary(file, []string{"github.com/i-execute/GTG"}, 0)
	if len(found) != 0 {
		t.Fatalf("embedded identifier flagged: %v", found)
	}
	t.Logf("identifier-embedding: ignored")
}

func TestLayerMarkerDetected(t *testing.T) {
	file := filepath.Join(t.TempDir(), "layer-binary")
	if err := os.WriteFile(file, []byte("init layer 236 ready"), 0o600); err != nil {
		t.Fatal(err)
	}
	found := scanBinary(file, nil, 236)
	if len(found) != 1 || found[0] != "layer:236" {
		t.Fatalf("layer marker missed: %v", found)
	}
	t.Logf("layer-marker: detected")
}

func TestMarkerSetCoversDottedNamesAndAuth(t *testing.T) {
	markers := collectMarkers(true)
	want := map[string]bool{
		"messages.sendMessage":        true,
		"auth.sendCode":               true,
		"auth.importBotAuthorization": true,
		"invokeWithLayer":             true,
		"initConnection":              true,
		"149.154.167.51":              true,
		"github.com/i-execute/GTG":    true,
	}
	have := map[string]bool{}
	for _, marker := range markers {
		have[marker] = true
	}
	for name := range want {
		if !have[name] {
			t.Fatalf("marker set missing %s", name)
		}
	}
	if len(markers) < 1000 {
		t.Fatalf("marker set too small: %d", len(markers))
	}
	t.Logf("marker-set: %d entries", len(markers))
}

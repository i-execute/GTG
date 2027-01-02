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

func TestFrozenCatalogMatchesEveryParsedDescriptor(t *testing.T) {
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
	body, err := io.ReadAll(gz)
	if err != nil {
		t.Fatal(err)
	}
	s, err := botdocs.Parse(body)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, m := range s.Methods {
		names[m.Name] = true
	}
	for _, v := range s.Types {
		names[v.Name] = true
	}
	for _, name := range []string{"getWebhookInfo", "getMe", "logOut", "close", "getForumTopicIconStickers", "getMyStarBalance", "removeMyProfilePhoto", "getAvailableGifts", "ForumTopicClosed", "ForumTopicReopened", "CallbackGame", "InputFile", "GeneralForumTopicHidden", "VideoChatStarted", "DisabledButton"} {
		if !names[name] {
			t.Errorf("official source descriptor %s absent", name)
		}
	}
	spec, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("../../botapi/spec.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(append(spec, '\n'), want) {
		t.Fatal("parsed frozen official source differs from committed spec")
	}
}

func TestOnlyUnambiguousEmptyDescriptors(t *testing.T) {
	base := `<h4><a name="revision"></a>Revision</h4><h4><a name="status"></a>Status</h4><p>Currently holds no information.</p><h4><a name="getstatus"></a>getStatus</h4><p>Requires no parameters.</p>`
	s, err := botdocs.Parse([]byte(base))
	if err != nil || len(s.Methods) != 1 || len(s.Types) != 1 {
		t.Fatalf("descriptors: %+v %v", s, err)
	}
	if _, err := botdocs.Parse([]byte(base + `<h4><a name="senditem"></a>sendItem</h4><p>Use this method to send an item.</p>`)); err == nil {
		t.Fatal("lost parameter table accepted as a zero-argument method")
	}
	s, err = botdocs.Parse([]byte(base + `<h3>Notes</h3><p>Requires no parameters.</p><h4><a name="another-topic"></a>Other options</h4><p>Currently holds no information.</p>`))
	if err != nil || len(s.Methods) != 1 || len(s.Types) != 1 {
		t.Fatalf("prose leaked into descriptors: %+v %v", s, err)
	}
}

func TestUnchangedSpecKeepsVerifiedOriginalPage(t *testing.T) {
	dir := t.TempDir()
	spec, gz := filepath.Join(dir, "spec.json"), filepath.Join(dir, "source.html.gz")
	base := []byte(`<h4><a name="revision"></a>Revision</h4><h4><a name="status"></a>Status</h4><p>Currently holds no information.</p><h4><a name="getstatus"></a>getStatus</h4><p>Requires no parameters.</p>`)
	one := append(append([]byte(nil), base...), []byte("<!-- page generated in 1.0ms -->")...)
	two := append(append([]byte(nil), base...), []byte("<!-- page generated in 2.0ms -->")...)
	if err := updateSpec(spec, gz, one); err != nil {
		t.Fatal(err)
	}
	s1, _ := os.ReadFile(spec)
	g1, _ := os.ReadFile(gz)
	if err := updateSpec(spec, gz, two); err != nil {
		t.Fatal(err)
	}
	s2, _ := os.ReadFile(spec)
	g2, _ := os.ReadFile(gz)
	if !bytes.Equal(s1, s2) || !bytes.Equal(g1, g2) {
		t.Fatal("render-only HTML change dirtied the source pin")
	}
	if err := os.WriteFile(gz, []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := updateSpec(spec, gz, two); err != nil {
		t.Fatal(err)
	}
	s3, err := snapshotSpec(gz, botdocs.Parse)
	if err != nil || s3.Digest == "" {
		t.Fatal(err)
	}
	next := append(append([]byte(nil), base...), []byte(`<h4><a name="getnew"></a>getNew</h4><p>Requires no parameters.</p>`)...)
	if err := updateSpec(spec, gz, next); err != nil {
		t.Fatal(err)
	}
	s4, err := snapshotSpec(gz, botdocs.Parse)
	if err != nil || len(s4.Methods) != 2 || s4.Digest == s3.Digest {
		t.Fatalf("semantic update not retained: %+v %v", s4, err)
	}
}

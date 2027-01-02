package botapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
)

type albumRoundTrip func(*http.Request) (*http.Response, error)

func (f albumRoundTrip) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestAlbumNestedFilesAndUnmodifiedCaptions(t *testing.T) {
	for _, variant := range []string{"slice-any", "slice-map", "slice-params"} {
		t.Run(variant, func(t *testing.T) {
			photo := map[string]any{"type": "photo", "media": Upload{Name: "a.jpg", Data: []byte("file a")}, "caption": "attach://7 is not a file"}
			video := map[string]any{"type": "video", "media": Upload{Name: "b.mp4", Data: []byte("file b")}, "thumbnail": Upload{Name: "c.jpg", Data: []byte("file c")}, "caption": "attach://0"}
			var media any
			switch variant {
			case "slice-any":
				media = []any{photo, video}
			case "slice-map":
				media = []map[string]any{photo, video}
			case "slice-params":
				media = []Params{Params(photo), Params(video)}
			}
			client, err := New("test", WithHTTPClient(&http.Client{Transport: albumRoundTrip(func(req *http.Request) (*http.Response, error) {
				if req.URL.Path != "/bottest/sendMediaGroup" {
					return nil, fmt.Errorf("wrong path %s", req.URL.Path)
				}
				kind, opts, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
				if err != nil || kind != "multipart/form-data" {
					return nil, fmt.Errorf("unexpected form %s %v", kind, err)
				}
				rd := multipart.NewReader(req.Body, opts["boundary"])
				fields, files := map[string]string{}, map[string]string{}
				for {
					part, e := rd.NextPart()
					if e == io.EOF {
						break
					}
					if e != nil {
						return nil, e
					}
					v, e := io.ReadAll(part)
					if e != nil {
						return nil, e
					}
					if part.FileName() != "" {
						files[part.FormName()] = string(v)
					} else {
						fields[part.FormName()] = string(v)
					}
				}
				var album []map[string]string
				if err = json.Unmarshal([]byte(fields["media"]), &album); err != nil || len(album) != 2 {
					return nil, fmt.Errorf("bad album: %v %v", album, err)
				}
				if album[0]["caption"] != "attach://7 is not a file" || album[1]["caption"] != "attach://0" {
					return nil, fmt.Errorf("changed captions: %v", album)
				}
				for _, pair := range [][2]string{{album[0]["media"], "file a"}, {album[1]["media"], "file b"}, {album[1]["thumbnail"], "file c"}} {
					key, ok := strings.CutPrefix(pair[0], "attach://")
					if !ok || files[key] != pair[1] {
						return nil, fmt.Errorf("bad attachment %v %v", pair, files)
					}
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true,"result":[]}`)), Header: make(http.Header), Request: req}, nil
			})}))
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			if _, err := client.Call(context.Background(), "sendMediaGroup", Params{"chat_id": int64(10), "media": media}); err != nil {
				t.Fatal(err)
			}
			if _, ok := photo["media"].(Upload); !ok {
				t.Fatalf("caller-owned media changed: %+v", photo)
			}
		})
	}
}
func TestMultipartCombinedLimitIncludesHeaders(t *testing.T) {
	c, e := New("test", WithLimits(1024, 1024, 1024))
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	file := Upload{Name: "a.jpg", Data: make([]byte, 600)}
	_, _, e = c.encode(Params{"media": []any{map[string]any{"media": file}, map[string]any{"media": file}}})
	if e != ErrLimit {
		t.Fatalf("combined limit = %v", e)
	}
}
func TestGetUpdatesResetSelection(t *testing.T) {
	for _, allowed := range [][]string{nil, {}, {"message_reaction"}} {
		c, e := New("test", WithHTTPClient(&http.Client{Transport: albumRoundTrip(func(r *http.Request) (*http.Response, error) {
			var p map[string]json.RawMessage
			if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
				t.Fatal(err)
			}
			got, present := p["allowed_updates"]
			expected, _ := json.Marshal(allowed)
			if string(p["offset"]) != "-2" || present != (allowed != nil) || (present && string(got) != string(expected)) {
				t.Fatalf("unexpected params %+v", p)
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true,"result":[]}`)), Header: make(http.Header), Request: r}, nil
		})}))
		if e != nil {
			t.Fatal(e)
		}
		_, e = c.GetUpdates(context.Background(), -2, 0, allowed)
		c.Close()
		if e != nil {
			t.Fatal(e)
		}
	}
}

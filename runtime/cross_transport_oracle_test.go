package runtime

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/i-execute/GTG/botapi"
	"github.com/i-execute/GTG/schema"
)

type crossMessageExpectation struct {
	Kind, Text                                                       string
	Thread, Chat, Sender, ID, Date, Width, Height, Duration, ClipDur int64
	Edited, Live                                                     bool
	Lat, Lon                                                         float64
}

func (e crossMessageExpectation) check(u Update) error {
	m := u.PrimaryMessage()
	if m == nil || m.ID != e.ID || m.Chat.ID != e.Chat || u.UserID() != e.Sender || m.Date != e.Date || m.MessageThreadID != e.Thread || !m.IsTopicMessage || (u.EditedMessage != nil) != e.Edited || m.Kind.String() != e.Kind {
		return fmt.Errorf("wrong identity/route: %+v expected %+v", m, e)
	}
	text := m.Caption.String()
	if e.Kind == "text" {
		text = m.Text.String()
	}
	if text != e.Text {
		return fmt.Errorf("text=%q expected %q", text, e.Text)
	}
	switch e.Kind {
	case "photo":
		p := m.Photo()
		if p == nil || p.Width != e.Width || p.Height != e.Height || !p.HasSpoiler || p.Live != e.Live {
			return fmt.Errorf("photo %+v", p)
		}
		if e.Live && (p.Clip == nil || p.Clip.Duration != e.ClipDur) {
			return fmt.Errorf("clip %+v", p.Clip)
		}
	case "audio", "voice", "video":
		d := m.Media.Document
		if d == nil || d.Duration != e.Duration || d.Width != e.Width || d.Height != e.Height || d.Voice != (e.Kind == "voice") {
			return fmt.Errorf("file %+v", d)
		}
	case "location":
		l := m.Location()
		if l == nil || math.Abs(l.Latitude-e.Lat) > 1e-12 || math.Abs(l.Longitude-e.Lon) > 1e-12 {
			return fmt.Errorf("location %+v", l)
		}
	case "poll":
		p := m.Poll()
		if p == nil || p.Question.String() != "choose?" || len(p.Answers) != 2 || p.Answers[0].Text.String() != "A" || p.Answers[1].Text.String() != "B" {
			return fmt.Errorf("poll %+v", p)
		}
	}
	return nil
}

func TestIndependentCrossTransportForumRouting(t *testing.T) {
	path := os.Getenv("GTG_RUNTIME_CROSS_ORACLE")
	if path == "" {
		path = "testdata/cross-transport-237.jsonl"
	}
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	type fixture struct {
		Expected crossMessageExpectation
		Native   string
		Bot      json.RawMessage
	}
	var all []fixture
	byID := map[int64]crossMessageExpectation{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var v fixture
		if e := json.Unmarshal(scanner.Bytes(), &v); e != nil {
			t.Fatal(e)
		}
		if _, dup := byID[v.Expected.ID]; dup {
			t.Fatalf("duplicate expected message id %d", v.Expected.ID)
		}
		byID[v.Expected.ID] = v.Expected
		all = append(all, v)
	}
	if e := scanner.Err(); e != nil || len(all) < 18 {
		t.Fatal(e, len(all))
	}
	router := NewRouter()
	var seenNative, seenBot atomic.Int64
	var receipts sync.Map
	if _, e := router.Handle(0, 0, func(_ context.Context, u Update) error {
		m := u.PrimaryMessage()
		if m == nil {
			return fmt.Errorf("empty message")
		}
		expect, ok := byID[m.ID]
		if !ok {
			return fmt.Errorf("unexpected message %d", m.ID)
		}
		copy := u.Copy()
		if e := expect.check(copy); e != nil {
			return e
		}
		if _, dup := receipts.LoadOrStore([2]int64{int64(u.Transport), m.ID}, struct{}{}); dup {
			return fmt.Errorf("duplicate delivery of %d on %v", m.ID, u.Transport)
		}
		if u.Transport == TransportBotAPI {
			seenBot.Add(1)
		} else if u.Transport == TransportMTProto {
			seenNative.Add(1)
		} else {
			return fmt.Errorf("bad transport")
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	api, e := botapi.New("test")
	if e != nil {
		t.Fatal(e)
	}
	defer api.Close()
	c, e := NewClient(WithTransport(TransportBotAPI), WithBotAPI(api), WithRouter(router))
	if e != nil {
		t.Fatal(e)
	}
	h, e := c.WebhookHandler()
	if e != nil {
		t.Fatal(e)
	}
	server := httptest.NewServer(h)
	defer server.Close()
	sch := schema.Builtin()
	for _, v := range all {
		b, e := hex.DecodeString(v.Native)
		if e != nil {
			t.Fatal(e)
		}
		d, unknown, e := sch.Decode(b)
		if e != nil || unknown != nil {
			t.Fatal(e, unknown)
		}
		u, e := DecodeMTProtoUpdateWithSchema(d, sch)
		if e != nil || len(u) != 1 {
			t.Fatalf("TL projection %s: %v", v.Expected.Kind, e)
		}
		if e := router.Dispatch(context.Background(), u[0]); e != nil {
			t.Fatalf("native %s: %v", v.Expected.Kind, e)
		}
		res, e := server.Client().Post(server.URL, "application/json", bytes.NewReader(v.Bot))
		if e != nil {
			t.Fatal(e)
		}
		_, _ = io.Copy(io.Discard, res.Body)
		_ = res.Body.Close()
		if res.StatusCode != http.StatusNoContent {
			u, e := DecodeBotUpdate(v.Bot)
			if e == nil {
				e = v.Expected.check(u)
			}
			t.Fatalf("bot webhook %s/%d status %d: %v", v.Expected.Kind, v.Expected.ID, res.StatusCode, e)
		}
	}
	if seenNative.Load() != int64(len(all)) || seenBot.Load() != int64(len(all)) {
		t.Fatalf("routes native=%d bot=%d expected each=%d", seenNative.Load(), seenBot.Load(), len(all))
	}
}

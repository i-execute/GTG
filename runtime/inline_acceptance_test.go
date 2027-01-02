package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/updates"
)

func TestArticleAnswersUseUniqueIDsAndLosslessTextOnBothTransports(t *testing.T) {
	var count atomic.Int32
	requests := make(chan map[string]any, 64)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var value map[string]any
		if e := json.NewDecoder(r.Body).Decode(&value); e != nil {
			t.Error(e)
		}
		requests <- value
		count.Add(1)
		w.Write([]byte(`{"ok":true,"result":true}`))
	}))
	defer server.Close()
	b, e := NewClient(WithTransport(TransportBotAPI), WithBotAPI(newBotClient(t, server)), WithRouter(NewRouter()))
	if e != nil {
		t.Fatal(e)
	}
	record := &mtAnswerRecorder{reply: "boolTrue"}
	state, e := updates.New(updates.Snapshot{})
	if e != nil {
		t.Fatal(e)
	}
	a, e := NewMTProtoAdapter(record, state, entities.New(), time.Second)
	if e != nil {
		t.Fatal(e)
	}
	m, e := NewClient(WithTransport(TransportMTProto), WithMTProto(a), WithRouter(NewRouter()))
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	good := InlineResult{ID: strings.Repeat("😀", 16), Title: "Вариант", Text: "猫", Description: "ok", URL: "https://example.invalid/"}
	for name, results := range map[string][]InlineResult{
		"duplicate":   {good, good},
		"id-bytes":    {{ID: "x\xff", Title: "x", Text: "x"}},
		"title":       {{ID: "x", Title: "x\xff", Text: "x"}},
		"text":        {{ID: "x", Title: "x", Text: "x\xff"}},
		"description": {{ID: "x", Title: "x", Text: "x", Description: "x\xff"}},
		"url":         {{ID: "x", Title: "x", Text: "x", URL: "https://x/\xff"}},
		"long-id":     {{ID: good.ID + "x", Title: "x", Text: "x"}},
	} {
		t.Run(name, func(t *testing.T) {
			n1, n2 := count.Load(), len(record.calls)
			for _, c := range []*Client{b, m} {
				if _, e := c.AnswerInline(ctx, Bytes("1"), results, 0); !errors.Is(e, ErrClient) {
					t.Errorf("want ErrClient got %v", e)
				}
			}
			if count.Load() != n1 || len(record.calls) != n2 {
				t.Error("invalid article was sent")
			}
		})
	}
	if _, e := b.AnswerInline(ctx, Bytes(`opaque\u002Fid`), []InlineResult{good}, 0); e != nil {
		t.Fatal(e)
	}
	if _, e := m.AnswerInline(ctx, Bytes("-99"), []InlineResult{good}, 0); e != nil {
		t.Fatal(e)
	}
	found := false
	for len(requests) > 0 {
		v := <-requests
		if v["inline_query_id"] == "opaque/id" {
			item := v["results"].([]any)[0].(map[string]any)
			if item["id"] != good.ID || item["title"] != good.Title {
				t.Fatal(item)
			}
			found = true
		}
	}
	if !found {
		t.Fatal("valid opaque HTTP id not kept")
	}
	for _, id := range []Bytes{Bytes(`broken\!`), Bytes{0xff}, Bytes(`x\ud800`)} {
		t.Run("invalid-opaque", func(t *testing.T) {
			n := count.Load()
			if _, e := b.AnswerInline(ctx, id, nil, 0); !errors.Is(e, ErrClient) {
				t.Errorf("inline: %v", e)
			}
			if _, e := b.AnswerCallback(ctx, id, "", false); !errors.Is(e, ErrClient) {
				t.Errorf("callback: %v", e)
			}
			if count.Load() != n {
				t.Error("invalid ID was sent")
			}
		})
	}
}

func TestAnswerQueryIDDoesNotAlterLegitimateReplacementCharacters(t *testing.T) {
	for in, want := range map[string]string{
		`abc/%+12`:              "abc/%+12",
		`abc\ufffd`:             "abc�",
		`abc\ud83d\ude00\ufffd`: "abc😀�",
		`�\\ud800`:              "�\\ud800",
		`\u8c93`:                "貓",
	} {
		if got, ok := answerQueryID(Bytes(in)); !ok || got != want {
			t.Errorf("%q => %q, %t", in, got, ok)
		}
	}
}

package runtime

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/updates"
)

type oldInlineOnly struct {
	MTProtoTransport
	calls int
}

func (r *oldInlineOnly) AnswerInline(context.Context, Bytes, []InlineResult, time.Duration) (bool, error) {
	r.calls++
	return true, nil
}

func TestInlineArticlePagesKeepCacheScopeAndOffsetAcrossTransports(t *testing.T) {
	ch := make(chan map[string]any, 2)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m map[string]any
		if e := json.NewDecoder(r.Body).Decode(&m); e != nil {
			t.Error(e)
		}
		ch <- m
		w.Write([]byte(`{"ok":true,"result":true}`))
	}))
	defer srv.Close()
	b, e := NewClient(WithTransport(TransportBotAPI), WithBotAPI(newBotClient(t, srv)), WithRouter(NewRouter()))
	if e != nil {
		t.Fatal(e)
	}
	record := &mtAnswerRecorder{reply: "boolTrue"}
	st, _ := updates.New(updates.Snapshot{})
	a, e := NewMTProtoAdapter(record, st, entities.New(), time.Second)
	if e != nil {
		t.Fatal(e)
	}
	native, e := NewClient(WithTransport(TransportMTProto), WithMTProto(a), WithRouter(NewRouter()))
	if e != nil {
		t.Fatal(e)
	}
	f, e := os.Open("testdata/inline-page.jsonl")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	article := []InlineResult{{ID: "id/7", Title: "result", Text: "answer 💬"}}
	sc := bufio.NewScanner(f)
	cases := 0
	for sc.Scan() {
		var oracle struct {
			Personal     bool
			Offset, Wire string
		}
		if e = json.Unmarshal(sc.Bytes(), &oracle); e != nil {
			t.Fatal(e)
		}
		opt := InlinePageOptions{CacheTime: 7 * time.Second, NextOffset: oracle.Offset}
		if !oracle.Personal {
			opt.Scope = InlineCacheShared
		}
		for _, c := range []*Client{b, native} {
			if _, e := c.AnswerInlinePage(t.Context(), Bytes("-411"), article, opt); e != nil {
				t.Fatal(e)
			}
		}
		q := <-ch
		if q["cache_time"] != float64(7) || q["inline_query_id"] != "-411" {
			t.Fatal(q)
		}
		personal, _ := q["is_personal"].(bool)
		offset, _ := q["next_offset"].(string)
		if personal != oracle.Personal || offset != oracle.Offset {
			t.Fatal(q)
		}
		if len(record.calls) != cases+1 {
			t.Fatal("missing TL packet")
		}
		wire, e := schema.Builtin().EncodeStrict(record.calls[cases])
		if e != nil {
			t.Fatal(e)
		}
		source, e := hex.DecodeString(oracle.Wire)
		if e != nil || !bytes.Equal(source, wire) {
			t.Fatalf("TDLib wire differs on case %d: %x / %x: %v", cases, source, wire, e)
		}
		cases++
	}
	if sc.Err() != nil || cases != 6 {
		t.Fatal(cases, sc.Err())
	}
	for _, opts := range []InlinePageOptions{{Scope: 222}, {NextOffset: strings.Repeat("🧩", 16) + "a"}, {NextOffset: "bad\xff"}} {
		for _, c := range []*Client{b, native} {
			if _, e := c.AnswerInlinePage(t.Context(), Bytes("-411"), article, opts); !errors.Is(e, ErrClient) {
				t.Fatal(e)
			}
		}
	}
	if len(record.calls) != cases || len(ch) > 0 {
		t.Fatal("invalid options sent")
	}
	if _, e := b.AnswerInline(t.Context(), Bytes("id"), article, time.Second); e != nil {
		t.Fatal(e)
	}
	if q := <-ch; q["is_personal"] != nil || q["next_offset"] != nil {
		t.Fatal("legacy behavior changed", q)
	}
}
func TestInlinePersonalPageCannotFallBackToPublicResults(t *testing.T) {
	old := &oldInlineOnly{}
	c, e := NewClient(WithTransport(TransportMTProto), WithMTProto(old), WithRouter(NewRouter()))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = c.AnswerInlinePage(t.Context(), Bytes("41"), nil, InlinePageOptions{CacheTime: time.Minute}); !errors.Is(e, ErrTransport) || old.calls != 0 {
		t.Fatal("degraded personal cache to global", e, old.calls)
	}
	if _, e = c.AnswerInline(t.Context(), Bytes("41"), nil, time.Minute); e != nil || old.calls != 1 {
		t.Fatal("broke legacy caller", e, old.calls)
	}
	ds := schema.Builtin().Declarations()
	for i, d := range ds {
		if d.Name == "messages.setInlineBotResults" {
			fs := d.Fields[:0]
			for _, field := range d.Fields {
				if field.Name != "private" {
					fs = append(fs, field)
				}
			}
			ds[i].Fields = fs
			break
		}
	}
	active, e := tl.Build(ds)
	if e != nil {
		t.Fatal(e)
	}
	a, src := makePinnedRuntime(t, active)
	if _, e = a.AnswerInlinePage(t.Context(), Bytes("41"), nil, InlinePageOptions{CacheTime: time.Minute}); !errors.Is(e, ErrMTProto) || src.bound != 0 {
		t.Fatal("sent a shared answer under a layer without a private flag", e, src.bound)
	}
}

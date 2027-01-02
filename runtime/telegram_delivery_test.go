package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/i-execute/GTG/botapi"
)

func TestPollingOneShotNegativeOffsetAndExplicitEmptyFilter(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	var calls int
	b, err := botapi.New("test", botapi.WithHTTPClient(&http.Client{Transport: captureBotRequest(func(req *http.Request) (*http.Response, error) {
		var p map[string]json.RawMessage
		if e := json.NewDecoder(req.Body).Decode(&p); e != nil {
			t.Fatal(e)
		}
		if string(p["allowed_updates"]) != "[]" {
			t.Fatalf("filter was not reset: %s", p["allowed_updates"])
		}
		calls++
		result := "[]"
		switch calls {
		case 1:
			if string(p["offset"]) != "-1" {
				t.Fatal("missing initial -1")
			}
		case 2:
			if _, ok := p["offset"]; ok {
				t.Fatalf("replayed bootstrap offset: %v", p)
			}
			result = `[{"update_id":65,"message":{"message_id":1,"date":2,"chat":{"id":4,"type":"private"},"text":"ok"}}]`
		case 3:
			if string(p["offset"]) != "66" {
				t.Fatal("wrong committed offset")
			}
			cancel()
		default:
			t.Fatalf("unexpected call %d", calls)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true,"result":` + result + `}`)), Request: req, Header: make(http.Header)}, nil
	})}))
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	router := NewRouter()
	var got []int64
	_, err = router.Handle(0, 0, func(_ context.Context, u Update) error { got = append(got, u.ID); return nil }, Type(KindMessage))
	if err != nil {
		t.Fatal(err)
	}
	c, err := NewClient(WithTransport(TransportBotAPI), WithBotAPI(b), WithRouter(router), WithPolling(-1, time.Second, []string{}...))
	if err != nil {
		t.Fatal(err)
	}
	if err = c.Run(ctx); !errors.Is(err, context.Canceled) || calls != 3 || len(got) != 1 || got[0] != 65 {
		t.Fatalf("run=%v calls=%d got=%v", err, calls, got)
	}
}

func TestWebhookCancellationReachesActiveHandler(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	b, err := botapi.New("test")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	r := NewRouter()
	entered := make(chan struct{})
	handlerDone := make(chan error, 1)
	_, err = r.Handle(0, 0, func(hctx context.Context, _ Update) error {
		close(entered)
		<-hctx.Done()
		handlerDone <- hctx.Err()
		return hctx.Err()
	})
	if err != nil {
		t.Fatal(err)
	}
	c, err := NewClient(WithTransport(TransportBotAPI), WithBotAPI(b), WithRouter(r), WithWebhook(l, "", 1024), WithShutdownTimeout(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- c.Run(ctx) }()
	requestDone := make(chan struct{})
	go func() {
		defer close(requestDone)
		resp, e := (&http.Client{Timeout: 4 * time.Second}).Post("http://"+l.Addr().String(), "application/json", strings.NewReader(`{"update_id":42}`))
		if e == nil {
			resp.Body.Close()
		}
	}()
	select {
	case <-entered:
	case <-time.After(4 * time.Second):
		t.Fatal("webhook did not enter")
	}
	cancel()
	select {
	case e := <-done:
		if !errors.Is(e, context.Canceled) {
			t.Fatalf("shutdown: %v", e)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("webhook did not finish")
	}
	select {
	case e := <-handlerDone:
		if !errors.Is(e, context.Canceled) {
			t.Error(e)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("handler did not finish")
	}
	select {
	case <-requestDone:
	case <-time.After(4 * time.Second):
		t.Fatal("request did not finish")
	}
}

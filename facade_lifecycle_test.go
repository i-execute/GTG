package gtg

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/botapi"
)

func TestCloseBotAPIStopsRequestsFromPublicFacade(t *testing.T) {
	var count atomic.Int32
	entered := make(chan struct{})
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if count.Add(1) == 1 {
			close(entered)
		}
		select {
		case <-r.Context().Done():
		case <-release:
		}
		io.WriteString(w, `{"ok":true,"result":true}`)
	}))
	defer server.Close()
	defer close(release)
	api, e := botapi.New("test", botapi.WithBaseURL(server.URL))
	if e != nil {
		t.Fatal(e)
	}
	defer api.Close()
	b, e := NewBot(WithTransport(BotAPI), WithBotAPI(api))
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { _, e := b.CallBotAPI(ctx, "getUpdates", nil); done <- e }()
	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal("request did not start")
	}
	if e := b.Close(); e != nil {
		t.Fatal(e)
	}
	select {
	case e := <-done:
		if !errors.Is(e, botapi.ErrClosed) {
			t.Fatalf("public close returned %v", e)
		}
	case <-ctx.Done():
		t.Fatal("request survived public Close")
	}
	if e = b.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = b.CallBotAPI(ctx, "getMe", nil); !errors.Is(e, botapi.ErrClosed) || count.Load() != 1 {
		t.Fatalf("post-close call: %v count=%d", e, count.Load())
	}
}

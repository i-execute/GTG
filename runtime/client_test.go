package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/botapi"
	"go.uber.org/goleak"
)

func newBotClient(t *testing.T, server *httptest.Server) *botapi.Client {
	t.Helper()
	client, err := botapi.New("token", botapi.WithBaseURL(server.URL), botapi.WithRetry(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestClientRunPollingAndResponses(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		defer request.Body.Close()
		switch request.URL.Path {
		case "/bottoken/getUpdates":
			if calls.Add(1) != 1 {
				t.Fatal("unexpected poll")
			}
			writer.Write([]byte(`{"ok":true,"result":[{"update_id":10,"message":{"message_id":2,"date":3,"from":{"id":4,"is_bot":false,"first_name":"A"},"chat":{"id":5,"type":"private"},"text":"hello"}}]}`))
		case "/bottoken/sendMessage":
			var value map[string]any
			if err := json.NewDecoder(request.Body).Decode(&value); err != nil {
				t.Fatal(err)
			}
			if value["text"] != "bold" {
				t.Fatalf("send = %#v", value)
			}
			writer.Write([]byte(`{"ok":true,"result":true}`))
		case "/bottoken/answerCallbackQuery", "/bottoken/answerInlineQuery":
			writer.Write([]byte(`{"ok":true,"result":true}`))
		default:
			writer.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	router := NewRouter()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if _, err := router.Handle(0, 0, func(context.Context, Update) error {
		cancel()
		return nil
	}, Type(KindMessage)); err != nil {
		t.Fatal(err)
	}
	client, err := NewClient(WithTransport(TransportBotAPI), WithBotAPI(newBotClient(t, server)), WithRouter(router), WithPolling(0, time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("run = %v", err)
	}
	if client.Offset() != 11 {
		t.Fatalf("offset = %d", client.Offset())
	}
	formatted, err := FormatMarkdown(`**bold**`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Send(context.Background(), 5, formatted); err != nil {
		t.Fatal(err)
	}
	if _, err := client.AnswerCallback(context.Background(), Bytes("query"), "ok", false); err != nil {
		t.Fatal(err)
	}
	if _, err := client.AnswerInline(context.Background(), Bytes("inline"), []InlineResult{{ID: "one", Title: "One", Text: "Text"}}, 0); err != nil {
		t.Fatal(err)
	}
}

func TestWebhookHandlerAndRun(t *testing.T) {
	defer goleak.VerifyNone(t)
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	router := NewRouter()
	var handled atomic.Int32
	if _, err := router.Handle(0, 0, func(context.Context, Update) error {
		handled.Add(1)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	client, err := NewClient(WithTransport(TransportBotAPI), WithBotAPI(newBotClient(t, server)), WithRouter(router))
	if err != nil {
		t.Fatal(err)
	}
	handler, err := client.WebhookHandler()
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"update_id":1,"message":{"message_id":2,"date":3,"chat":{"id":4,"type":"private"}}}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent || handled.Load() != 1 {
		t.Fatalf("webhook = %d %d", response.Code, handled.Load())
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- client.RunWebhook(ctx, listener) }()
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("webhook run = %v", err)
	}
}

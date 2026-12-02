package runtime

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/botapi"
	"go.uber.org/goleak"
)

func TestPollingRejectsMalformedAndDeduplicates(t *testing.T) {
	var malformed atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/bottoken/getUpdates" {
			writer.WriteHeader(http.StatusNotFound)
			return
		}
		if malformed.Load() {
			_, _ = writer.Write([]byte(`{"ok":true,"result":[{"update_id":"bad"}]}`))
			return
		}
		_, _ = writer.Write([]byte(`{"ok":true,"result":[{"update_id":1,"message":{"message_id":1,"date":1,"chat":{"id":1,"type":"private"}}},{"update_id":1,"message":{"message_id":1,"date":1,"chat":{"id":1,"type":"private"}}}]}`))
	}))
	defer server.Close()
	bot, err := botapi.New("token", botapi.WithBaseURL(server.URL), botapi.WithRetry(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouter()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var handled atomic.Int32
	if _, err := router.Handle(0, 0, func(context.Context, Update) error {
		handled.Add(1)
		cancel()
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	client, err := NewClient(WithTransport(TransportBotAPI), WithBotAPI(bot), WithRouter(router), WithPolling(0, time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Run(ctx); !errors.Is(err, context.Canceled) || handled.Load() != 1 || client.Offset() != 2 {
		t.Fatalf("dedup run=%v handled=%d offset=%d", err, handled.Load(), client.Offset())
	}
	malformed.Store(true)
	client, err = NewClient(WithTransport(TransportBotAPI), WithBotAPI(bot), WithRouter(NewRouter()), WithPolling(0, time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Run(context.Background()); !errors.Is(err, ErrUpdate) {
		t.Fatalf("malformed update = %v", err)
	}
}

func TestWebhookFailurePaths(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	bot, err := botapi.New("token", botapi.WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewClient(WithTransport(TransportBotAPI), WithBotAPI(bot), WithRouter(NewRouter()), WithWebhook(listener, "secret", 1024))
	if err != nil {
		t.Fatal(err)
	}
	handler, err := client.WebhookHandler()
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []struct {
		method string
		secret string
		body   string
		want   int
	}{
		{method: http.MethodGet, want: http.StatusMethodNotAllowed},
		{method: http.MethodPost, secret: "wrong", want: http.StatusUnauthorized},
		{method: http.MethodPost, secret: "secret", body: `{`, want: http.StatusBadRequest},
	} {
		request := httptest.NewRequest(value.method, "/", strings.NewReader(value.body))
		request.Header.Set("X-Telegram-Bot-Api-Secret-Token", value.secret)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != value.want {
			t.Fatalf("status = %d want %d", response.Code, value.want)
		}
	}
}

func TestRouterConcurrentNoLossOrDuplicate(t *testing.T) {
	defer goleak.VerifyNone(t)
	router := NewRouter()
	const count = 512
	seen := make([]bool, count)
	var mu sync.Mutex
	if _, err := router.Handle(0, 0, func(ctx context.Context, update Update) error {
		if update.ID < 0 || update.ID >= count {
			return ErrUpdate
		}
		mu.Lock()
		defer mu.Unlock()
		if seen[update.ID] {
			return ErrUpdate
		}
		seen[update.ID] = true
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	errors := make(chan error, count)
	for index := 0; index < count; index++ {
		group.Add(1)
		go func(identifier int) {
			defer group.Done()
			errors <- router.Dispatch(context.Background(), Update{ID: int64(identifier), Transport: TransportBotAPI})
		}(index)
	}
	group.Wait()
	close(errors)
	for err := range errors {
		if err != nil {
			t.Fatal(err)
		}
	}
	for index, value := range seen {
		if !value {
			t.Fatalf("missing update %d", index)
		}
	}
	router.Close()
}

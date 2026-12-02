package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"time"

	"github.com/i-execute/GTG/botapi"
	"github.com/i-execute/GTG/runtime"
)

func main() {
	var polls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/bottoken/getUpdates":
			if polls.Add(1) == 1 {
				_, _ = writer.Write([]byte(`{"ok":true,"result":[{"update_id":1,"message":{"message_id":1,"date":1,"from":{"id":2,"first_name":"A","is_bot":false},"chat":{"id":2,"type":"private"},"text":"echo"}}]}`))
				return
			}
			_, _ = writer.Write([]byte(`{"ok":true,"result":[]}`))
		case "/bottoken/sendMessage":
			_, _ = writer.Write([]byte(`{"ok":true,"result":true}`))
		default:
			writer.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	bot, err := botapi.New("token", botapi.WithBaseURL(server.URL), botapi.WithRetry(0, 0))
	if err != nil {
		panic(err)
	}
	router := runtime.NewRouter()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client, err := runtime.NewClient(runtime.WithTransport(runtime.TransportBotAPI), runtime.WithBotAPI(bot), runtime.WithRouter(router), runtime.WithPolling(0, time.Second))
	if err != nil {
		panic(err)
	}
	_, err = router.Handle(0, 0, func(ctx context.Context, update runtime.Update) error {
		message := update.PrimaryMessage()
		if _, err := client.Send(ctx, message.Chat.ID, runtime.Plain(message.Text.String())); err != nil {
			return err
		}
		cancel()
		return nil
	}, runtime.Type(runtime.KindMessage))
	if err != nil {
		panic(err)
	}
	if err := client.Run(ctx); !errors.Is(err, context.Canceled) {
		panic(err)
	}
	fmt.Println("echo bot ok")
}

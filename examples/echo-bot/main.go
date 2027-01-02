package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"time"

	"github.com/i-execute/GTG/botapi"
	"github.com/i-execute/GTG/runtime"
)

func main() {
	var polls atomic.Int32
	var copied atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/bottoken/getUpdates":
			if polls.Add(1) == 1 {
				_, _ = writer.Write([]byte(`{"ok":true,"result":[{"update_id":1,"message":{"message_id":7,"date":1,"from":{"id":2,"first_name":"A","is_bot":false},"chat":{"id":2,"type":"private"},"sticker":{"file_id":"sticker-file","file_unique_id":"sticker-unique","type":"static","width":512,"height":512,"emoji":"😀"}}}]}`))
				return
			}
			_, _ = writer.Write([]byte(`{"ok":true,"result":[]}`))
		case "/bottoken/copyMessage":
			copied.Add(1)
			_, _ = writer.Write([]byte(`{"ok":true,"result":{"message_id":8}}`))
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
		if message == nil {
			return nil
		}
		if _, copyErr := bot.Call(ctx, "copyMessage", botapi.Params{"chat_id": message.Chat.ID, "from_chat_id": message.Chat.ID, "message_id": message.ID}); copyErr == nil {
			fmt.Fprintln(os.Stderr, "echo kind:", message.Kind)
			cancel()
			return nil
		}
		if _, forwardErr := bot.Call(ctx, "forwardMessage", botapi.Params{"chat_id": message.Chat.ID, "from_chat_id": message.Chat.ID, "message_id": message.ID}); forwardErr == nil {
			fmt.Fprintln(os.Stderr, "echo forwarded kind:", message.Kind)
			cancel()
			return nil
		}
		if _, textErr := bot.Call(ctx, "sendMessage", botapi.Params{"chat_id": message.Chat.ID, "text": "unsupported kind: " + message.Kind.String()}); textErr == nil {
			fmt.Fprintln(os.Stderr, "echo described kind:", message.Kind)
			cancel()
		}
		return nil
	}, runtime.Type(runtime.KindMessage))
	if err != nil {
		panic(err)
	}
	if err := client.Run(ctx); !errors.Is(err, context.Canceled) {
		panic(err)
	}
	if copied.Load() != 1 {
		panic("copyMessage was not called")
	}
	fmt.Println("echo bot ok")
}

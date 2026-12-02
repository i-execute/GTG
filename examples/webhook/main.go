package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/i-execute/GTG/botapi"
	"github.com/i-execute/GTG/runtime"
)

func main() {
	botServer := httptest.NewServer(http.NotFoundHandler())
	defer botServer.Close()
	bot, err := botapi.New("token", botapi.WithBaseURL(botServer.URL))
	if err != nil {
		panic(err)
	}
	router := runtime.NewRouter()
	if _, err := router.Handle(0, 0, func(ctx context.Context, update runtime.Update) error {
		if update.PrimaryMessage() == nil {
			panic("webhook update missing message")
		}
		return nil
	}, runtime.Type(runtime.KindMessage)); err != nil {
		panic(err)
	}
	client, err := runtime.NewClient(runtime.WithTransport(runtime.TransportBotAPI), runtime.WithBotAPI(bot), runtime.WithRouter(router))
	if err != nil {
		panic(err)
	}
	handler, err := client.WebhookHandler()
	if err != nil {
		panic(err)
	}
	server := httptest.NewServer(handler)
	defer server.Close()
	response, err := http.Post(server.URL, "application/json", bytes.NewBufferString(`{"update_id":1,"message":{"message_id":1,"date":1,"chat":{"id":1,"type":"private"}}}`))
	if err != nil {
		panic(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		panic("local webhook rejected")
	}
	fmt.Println("webhook ok")
}

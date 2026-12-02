package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/i-execute/GTG/botapi"
	"github.com/i-execute/GTG/runtime"
)

func main() {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/bottoken/answerInlineQuery" {
			writer.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = writer.Write([]byte(`{"ok":true,"result":true}`))
	}))
	defer server.Close()
	bot, err := botapi.New("token", botapi.WithBaseURL(server.URL))
	if err != nil {
		panic(err)
	}
	client, err := runtime.NewClient(runtime.WithTransport(runtime.TransportBotAPI), runtime.WithBotAPI(bot), runtime.WithRouter(runtime.NewRouter()))
	if err != nil {
		panic(err)
	}
	if _, err := client.AnswerInline(context.Background(), runtime.Bytes("query"), []runtime.InlineResult{{ID: "one", Title: "Local result", Text: "selected locally"}}, 0); err != nil {
		panic(err)
	}
	fmt.Println("inline ok")
}

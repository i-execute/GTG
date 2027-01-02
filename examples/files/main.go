package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/i-execute/GTG/botapi"
)

func main() {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/bottoken/sendDocument" {
			writer.WriteHeader(http.StatusNotFound)
			return
		}
		if err := request.ParseMultipartForm(1 << 20); err != nil {
			panic(err)
		}
		file, _, err := request.FormFile("document")
		if err != nil {
			panic(err)
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil || string(data) != "local file" {
			panic("file fake rejected upload")
		}
		_, _ = writer.Write([]byte(`{"ok":true,"result":true}`))
	}))
	defer server.Close()
	client, err := botapi.New("token", botapi.WithBaseURL(server.URL))
	if err != nil {
		panic(err)
	}
	if _, err := client.Call(context.Background(), "sendDocument", botapi.Params{"chat_id": int64(1), "document": botapi.Upload{Name: "local.txt", ContentType: "text/plain", Data: []byte("local file")}}); err != nil {
		panic(err)
	}
	fmt.Println("files ok")
}

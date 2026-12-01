package botapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestCatalogAndGeneratedMethods(t *testing.T) {
	if GeneratedSchemaDigest == "" || GeneratedSchemaRevision == "" {
		t.Fatal("generated metadata absent")
	}
	if len(Types()) < 200 || len(Methods()) < 100 {
		t.Fatal("generated catalog incomplete")
	}
	method, ok := Method("getUpdates")
	if !ok || method.Name != "getUpdates" || len(method.Parameters) == 0 {
		t.Fatal("generated method absent")
	}
	value, ok := Type("Update")
	if !ok || len(value.Fields) == 0 {
		t.Fatal("generated type absent")
	}
	client, err := New("test", WithBaseURL("http://127.0.0.1"))
	if err != nil {
		t.Fatal(err)
	}
	if client.Typed().Client != client {
		t.Fatal("typed client mismatch")
	}
	var user User
	if err := json.Unmarshal([]byte(`{"id":9,"is_bot":true,"first_name":"name","future":1}`), &user); err != nil || user.ID != 9 || !user.IsBot || user.FirstName != "name" {
		t.Fatalf("typed user = %#v %v", user, err)
	}
	params := SendMessageParams{ChatID: any(int64(1)), Text: "text"}.Params()
	if params["chat_id"] != int64(1) || params["text"] != "text" {
		t.Fatalf("typed params = %#v", params)
	}
}

func TestCallPreservesUnknownFieldsAndUnknownMethods(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/bot123:token/customMethod" {
			t.Fatalf("path = %s", request.URL.Path)
		}
		defer request.Body.Close()
		body, err := io.ReadAll(request.Body)
		if err != nil {
			t.Fatal(err)
		}
		if string(body) != `{"alpha":"beta"}` {
			t.Fatalf("body = %s", body)
		}
		writer.Header().Set("Content-Type", "application/json")
		writer.Write([]byte(`{"ok":true,"result":{"id":9,"unknown":{"nested":true}}}`))
	}))
	defer server.Close()
	client, err := New("123:token", WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.Call(context.Background(), "customMethod", Params{"alpha": "beta"})
	if err != nil {
		t.Fatal(err)
	}
	object, err := result.Object()
	if err != nil {
		t.Fatal(err)
	}
	if id, ok := object.Int64("id"); !ok || id != 9 {
		t.Fatalf("id = %d %t", id, ok)
	}
	unknown, ok := object.Object("unknown")
	if !ok || unknown == nil {
		t.Fatal("unknown field lost")
	}
	cloned := object.Clone()
	delete(object, "unknown")
	if _, ok := cloned.Object("unknown"); !ok {
		t.Fatal("clone changed")
	}
}

func TestCallRejectsBrokenAndErrorResponses(t *testing.T) {
	responses := []string{`{"ok":false,"error_code":400,"description":"bad"}`, `{"ok":true}`}
	var index atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		position := int(index.Add(1) - 1)
		writer.Header().Set("Content-Type", "application/json")
		writer.Write([]byte(responses[position]))
	}))
	defer server.Close()
	client, err := New("token", WithBaseURL(server.URL), WithRetry(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Call(context.Background(), "getMe", nil)
	if !errors.Is(err, ErrResponse) {
		t.Fatalf("error = %v", err)
	}
	_, err = client.Call(context.Background(), "getMe", nil)
	if !errors.Is(err, ErrResponse) {
		t.Fatalf("error = %v", err)
	}
}

func TestRetryAfterAndCancellation(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if calls.Add(1) == 1 {
			writer.Write([]byte(`{"ok":false,"error_code":429,"description":"slow","parameters":{"retry_after":1}}`))
			return
		}
		writer.Write([]byte(`{"ok":true,"result":true}`))
	}))
	defer server.Close()
	client, err := New("token", WithBaseURL(server.URL), WithRetry(1, time.Second))
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.Call(context.Background(), "sendMessage", nil)
	if err != nil {
		t.Fatal(err)
	}
	if value, err := result.Bool(); err != nil || !value || calls.Load() != 2 {
		t.Fatalf("retry result = %t %v calls=%d", value, err, calls.Load())
	}
	blocked := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		time.Sleep(50 * time.Millisecond)
		writer.Write([]byte(`{"ok":true,"result":true}`))
	}))
	defer blocked.Close()
	client, err = New("token", WithBaseURL(blocked.URL))
	if err != nil {
		t.Fatal(err)
	}
	contextValue, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err = client.Call(contextValue, "getMe", nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("cancellation = %v", err)
	}
}

func TestMultipartDownloadAndUpdates(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/bot123:token/sendDocument":
			if err := request.ParseMultipartForm(1 << 20); err != nil {
				t.Fatal(err)
			}
			file, header, err := request.FormFile("document")
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			data, err := io.ReadAll(file)
			if err != nil || string(data) != "content" || header.Filename != "sample.txt" || header.Header.Get("Content-Type") != "text/plain" {
				t.Fatalf("upload %q %q %q %v", data, header.Filename, header.Header.Get("Content-Type"), err)
			}
			writer.Write([]byte(`{"ok":true,"result":{"message_id":1}}`))
		case "/bot123:token/getUpdates":
			var value map[string]any
			if err := json.NewDecoder(request.Body).Decode(&value); err != nil {
				t.Fatal(err)
			}
			if value["offset"].(float64) != 7 {
				t.Fatal("offset missing")
			}
			writer.Write([]byte(`{"ok":true,"result":[{"update_id":8,"unknown_update":{"v":1}}]}`))
		case "/file/bot123:token/documents/item.txt":
			writer.Write([]byte("download"))
		default:
			writer.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	client, err := New("123:token", WithBaseURL(server.URL), WithLimits(1<<20, 1<<20, 1<<20))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Call(context.Background(), "sendDocument", Params{"chat_id": int64(1), "document": Upload{Name: "sample.txt", ContentType: "text/plain", Data: []byte("content")}}); err != nil {
		t.Fatal(err)
	}
	updates, err := client.GetUpdates(context.Background(), 7, 0, nil)
	if err != nil || len(updates) != 1 {
		t.Fatalf("updates = %v %d", err, len(updates))
	}
	if _, ok := updates[0].Object("unknown_update"); !ok {
		t.Fatal("unknown update field lost")
	}
	data, err := client.Download(context.Background(), "documents/item.txt")
	if err != nil || string(data) != "download" {
		t.Fatalf("download = %q %v", data, err)
	}
	if _, err := client.Download(context.Background(), "../item"); !errors.Is(err, ErrConfig) {
		t.Fatalf("traversal = %v", err)
	}
}

func TestWebhookSecretAndLimits(t *testing.T) {
	var calls atomic.Int32
	handler, err := Webhook(func(context context.Context, update Object) error {
		calls.Add(1)
		if _, ok := update.Int64("update_id"); !ok {
			t.Fatal("update id missing")
		}
		return nil
	}, WithWebhookSecret("secret"), WithWebhookLimit(1024))
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	defer server.Close()
	request, err := http.NewRequest(http.MethodPost, server.URL, strings.NewReader(`{"update_id":1}`))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("X-Telegram-Bot-Api-Secret-Token", "secret")
	response, err := http.DefaultClient.Do(request)
	if err != nil || response.StatusCode != http.StatusNoContent {
		t.Fatalf("valid webhook = %v %v", response, err)
	}
	response.Body.Close()
	request, err = http.NewRequest(http.MethodPost, server.URL, strings.NewReader(`{"update_id":1}`))
	if err != nil {
		t.Fatal(err)
	}
	response, err = http.DefaultClient.Do(request)
	if err != nil || response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("secret webhook = %v %v", response, err)
	}
	response.Body.Close()
	if calls.Load() != 1 {
		t.Fatalf("calls = %d", calls.Load())
	}
}

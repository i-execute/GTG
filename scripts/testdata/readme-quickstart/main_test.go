package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPublishedQuickstart(t *testing.T) {
	t.Setenv("BOT_TOKEN", "local-fixture")
	t.Setenv("CHAT_ID", "123")
	t.Setenv("GTG_SCHEMA_REFRESH_DISABLE", "1")
	original := http.DefaultClient
	defer func() { http.DefaultClient = original }()
	calls := 0
	http.DefaultClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != "POST" || r.URL.Host != "api.telegram.org" || r.URL.Path != "/botlocal-fixture/sendMessage" {
			t.Fatalf("unexpected method, host or path for fixture")
		}
		var payload struct {
			ChatID string `json:"chat_id"`
			Text   string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload.ChatID != "123" || payload.Text != "hello from GTG" {
			t.Fatalf("incorrect sendMessage payload: %#v", payload)
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"ok":true,"result":{"message_id":1}}`)), Request: r}, nil
	})}
	main()
	if calls != 1 {
		t.Fatalf("expected one mock request, got %d", calls)
	}
}

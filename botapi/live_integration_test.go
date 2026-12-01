//go:build integration

package botapi

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"
)

func TestLiveGetMe(t *testing.T) {
	if os.Getenv("GTG_LIVE") != "1" {
		t.Skip("live bot api check is not enabled")
	}
	token := os.Getenv("GTG_BOT_TOKEN")
	if token == "" {
		t.Skip("live bot api environment is incomplete")
	}
	client, err := New(token, WithRetry(0, 0))
	if err != nil {
		t.Fatal("live bot api client rejected configuration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	result, err := client.Call(ctx, "getMe", Params{})
	if err != nil {
		t.Fatal("live getMe failed")
	}
	var object Object
	if err := json.Unmarshal(result.Raw, &object); err != nil || object == nil {
		t.Fatal("live getMe result rejected")
	}
	if _, ok := object.Int64("id"); !ok {
		t.Fatal("live getMe result omitted id")
	}
}

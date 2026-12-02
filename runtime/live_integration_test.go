//go:build integration

package runtime

import (
	"context"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/i-execute/GTG/botapi"
)

func TestLiveBotAPILifecycle(t *testing.T) {
	if os.Getenv("GTG_LIVE") != "1" {
		t.Skip("live runtime check is not enabled")
	}
	token := os.Getenv("GTG_BOT_TOKEN")
	chatID, err := strconv.ParseInt(os.Getenv("GTG_CHAT_ID"), 10, 64)
	if token == "" || err != nil || chatID == 0 {
		t.Skip("live runtime environment is incomplete")
	}
	bot, err := botapi.New(token, botapi.WithRetry(0, 0))
	if err != nil {
		t.Fatal("live runtime bot client rejected configuration")
	}
	runtimeClient, err := NewClient(WithTransport(TransportBotAPI), WithBotAPI(bot), WithRouter(NewRouter()))
	if err != nil {
		t.Fatal("live runtime client rejected configuration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if _, err := bot.Call(ctx, "getMe", botapi.Params{}); err != nil {
		t.Fatal("live runtime getMe failed")
	}
	result, err := runtimeClient.Send(ctx, chatID, Plain("GTG runtime live check"))
	if err != nil {
		t.Fatal("live runtime send failed")
	}
	message, err := result.Object()
	if err != nil {
		t.Fatal("live runtime send result rejected")
	}
	messageID, ok := message.Int64("message_id")
	if !ok || messageID <= 0 {
		t.Fatal("live runtime send result omitted message id")
	}
	deleted := false
	defer func() {
		if !deleted {
			_, _ = bot.Call(context.Background(), "deleteMessage", botapi.Params{"chat_id": chatID, "message_id": messageID})
		}
	}()
	if _, err := bot.Call(ctx, "editMessageText", botapi.Params{"chat_id": chatID, "message_id": messageID, "text": "GTG runtime live check updated"}); err != nil {
		t.Fatal("live runtime edit failed")
	}
	if _, err := bot.Call(ctx, "deleteMessage", botapi.Params{"chat_id": chatID, "message_id": messageID}); err != nil {
		t.Fatal("live runtime delete failed")
	}
	deleted = true
}

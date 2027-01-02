package botapi_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/i-execute/GTG/botapi"
)

func TestRichPostConsumer(t *testing.T) {
	t.Setenv("GTG_SCHEMA_REFRESH_DISABLE", "1")
	target := "https://example.invalid/module"
	action := "commands:v1"
	const icon = "1234567890123456789"
	payload := botapi.SendRichMessageParams{
		ChatID: 17,
		RichMessage: botapi.InputRichMessage{Blocks: []botapi.InputRichBlock{
			botapi.InputRichBlockParagraph{Type: "paragraph", Text: botapi.RichTextSequence{
				botapi.RichTextCustomEmoji{Type: "custom_emoji", CustomEmojiID: icon, AlternativeText: "★"},
				botapi.RichTextBold{Type: "bold", Text: botapi.RichTextString(" Module")},
			}},
			botapi.InputRichBlockButtons{Type: "buttons", Buttons: []botapi.RichMessageButton{
				{Text: botapi.RichTextString("Source"), URL: &target},
			}},
		}},
		ReplyMarkup: botapi.InlineKeyboardMarkup{InlineKeyboard: [][]botapi.InlineKeyboardButton{
			{{Text: "Commands", CallbackData: &action}},
		}},
	}
	for _, keepIcon := range []bool{false, true} {
		t.Run(fmt.Sprintf("returned-icon-%t", keepIcon), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "POST" || r.URL.Path != "/botfixture/sendRichMessage" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				var got struct {
					ChatID int64                       `json:"chat_id"`
					Rich   botapi.InputRichMessage     `json:"rich_message"`
					Markup botapi.InlineKeyboardMarkup `json:"reply_markup"`
				}
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
					t.Error(err)
					http.Error(w, "bad fixture request", http.StatusBadRequest)
					return
				}
				if got.ChatID != 17 || !reflect.DeepEqual(got.Rich, payload.RichMessage) || !reflect.DeepEqual(got.Markup, payload.ReplyMarkup) {
					t.Errorf("unexpected request: %#v", got)
				}
				output := `"★"`
				if keepIcon {
					output = `{"type":"custom_emoji","custom_emoji_id":"1234567890123456789","alternative_text":"★"}`
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"ok":true,"result":{"message_id":19,"rich_message":{"blocks":[{"type":"paragraph","text":[%s,{"type":"bold","text":" Module"}]}]}}}`, output)
			}))
			defer server.Close()
			client, err := botapi.New("fixture", botapi.WithBaseURL(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			result, err := client.Typed().SendRichMessage(t.Context(), payload)
			if err != nil {
				t.Fatal(err)
			}
			var msg botapi.Message
			if err := result.Decode(&msg); err != nil {
				t.Fatal(err)
			}
			if msg.MessageID != 19 || msg.RichMessage == nil || len(msg.RichMessage.Blocks) != 1 {
				t.Fatal("missing response message")
			}
			para, ok := msg.RichMessage.Blocks[0].(botapi.RichBlockParagraph)
			if !ok {
				t.Fatalf("unexpected block %T", msg.RichMessage.Blocks[0])
			}
			seq, ok := para.Text.(botapi.RichTextSequence)
			if !ok || len(seq) != 2 {
				t.Fatalf("unexpected paragraph %T", para.Text)
			}
			emoji, ok := seq[0].(botapi.RichTextCustomEmoji)
			if ok != keepIcon || (ok && emoji.CustomEmojiID != icon) || (!ok && seq[0] != botapi.RichTextString("★")) {
				t.Errorf("wrong returned emoji: %#v", seq[0])
			}
		})
	}
}

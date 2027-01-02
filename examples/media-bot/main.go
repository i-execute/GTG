package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"time"

	"github.com/i-execute/GTG/botapi"
	"github.com/i-execute/GTG/runtime"
)

func describe(message *runtime.Message) string {
	switch message.Kind {
	case runtime.KindText:
		return fmt.Sprintf("text(%d chars)", len(message.Text.String()))
	case runtime.KindPhoto:
		if photo := message.Photo(); photo != nil {
			return fmt.Sprintf("photo(%dx%d)", photo.Width, photo.Height)
		}
		return "photo"
	case runtime.KindSticker:
		sticker := message.Sticker()
		if sticker != nil {
			return fmt.Sprintf("sticker(%s)", sticker.StickerFormat.String())
		}
		return "sticker"
	case runtime.KindPoll:
		if poll := message.Poll(); poll != nil {
			return fmt.Sprintf("poll(%s)", poll.Question.String())
		}
		return "poll"
	case runtime.KindDice:
		return fmt.Sprintf("dice(%d)", message.Dice().Value)
	case runtime.KindLocation:
		return "location"
	case runtime.KindContact:
		return "contact"
	case runtime.KindDocument:
		return "document"
	case runtime.KindVideo:
		return "video"
	case runtime.KindAnimation:
		return "animation"
	case runtime.KindVoice:
		return "voice"
	case runtime.KindVideoNote:
		return "video_note"
	case runtime.KindAudio:
		return "audio"
	default:
		return "kind=" + message.Kind.String()
	}
}

func main() {
	updates := []string{
		`{"update_id":1,"message":{"message_id":1,"date":1,"from":{"id":2,"first_name":"A","is_bot":false},"chat":{"id":2,"type":"private"},"text":"hello"}}`,
		`{"update_id":2,"message":{"message_id":2,"date":2,"from":{"id":2,"first_name":"A","is_bot":false},"chat":{"id":2,"type":"private"},"photo":[{"file_id":"p","file_unique_id":"pu","width":90,"height":90},{"file_id":"p2","file_unique_id":"p2u","width":800,"height":800}],"caption":"pic"}}`,
		`{"update_id":3,"message":{"message_id":3,"date":3,"from":{"id":2,"first_name":"A","is_bot":false},"chat":{"id":2,"type":"private"},"sticker":{"file_id":"s","file_unique_id":"su","type":"regular","width":512,"height":512,"is_animated":false,"is_video":true}}}`,
		`{"update_id":4,"message":{"message_id":4,"date":4,"from":{"id":2,"first_name":"A","is_bot":false},"chat":{"id":2,"type":"private"},"poll":{"id":"1","question":"q","options":[{"text":"a","voter_count":0},{"text":"b","voter_count":0}],"total_voter_count":0,"is_closed":false,"is_anonymous":true,"type":"regular"}}}`,
		`{"update_id":5,"message":{"message_id":5,"date":5,"from":{"id":2,"first_name":"A","is_bot":false},"chat":{"id":2,"type":"private"},"dice":{"emoji":"🎲","value":3}}}`,
	}
	var mu sync.Mutex
	index := 0
	replies := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/bottoken/getUpdates":
			mu.Lock()
			defer mu.Unlock()
			if index < len(updates) {
				payload := `{"ok":true,"result":[` + updates[index] + `]}`
				index++
				_, _ = writer.Write([]byte(payload))
				return
			}
			_, _ = writer.Write([]byte(`{"ok":true,"result":[]}`))
		case "/bottoken/sendMessage":
			mu.Lock()
			replies++
			mu.Unlock()
			_, _ = writer.Write([]byte(`{"ok":true,"result":{"message_id":99}}`))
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
		reply := describe(message)
		if _, sendErr := bot.Call(ctx, "sendMessage", botapi.Params{"chat_id": message.Chat.ID, "text": reply}); sendErr != nil {
			return sendErr
		}
		fmt.Fprintln(os.Stderr, "handled:", reply)
		mu.Lock()
		done := replies >= len(updates)
		mu.Unlock()
		if done {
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
	if replies != len(updates) {
		panic(fmt.Sprintf("replies %d != %d", replies, len(updates)))
	}
	fmt.Println("media bot ok")
}

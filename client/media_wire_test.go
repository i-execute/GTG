package client

import (
	"context"
	"crypto/rand"
	"sync"
	"testing"
	"time"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/runtime"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/updates"
	"go.uber.org/goleak"
)

func mediaUpdate(t *testing.T, id int32, media tl.Dynamic, extra map[string]any) tl.Dynamic {
	t.Helper()
	fields := map[string]any{
		"id":      id,
		"date":    int32(100),
		"message": "",
		"flags":   int32(0),
	}
	peer, err := bootstrap.FakeDynamic("peerUser", map[string]any{"user_id": int64(9)})
	if err != nil {
		t.Fatal(err)
	}
	fields["peer_id"] = peer
	if media.Name != "" {
		fields["media"] = media
		fields["flags"] = int32(1 << 9)
	}
	for key, value := range extra {
		fields[key] = value
	}
	message, err := bootstrap.FakeDynamic("message", fields)
	if err != nil {
		t.Fatal(err)
	}
	update, err := bootstrap.FakeDynamic("updateNewMessage", map[string]any{
		"message":   message,
		"pts":       id - 5,
		"pts_count": int32(1),
	})
	if err != nil {
		t.Fatal(err)
	}
	return update
}

func mediaDifferencePayload(t *testing.T, full bool) []byte {
	t.Helper()
	if !full {
		return fakeDifferencePayload(t, false)
	}
	updates := []any{}

	stickerAttr, err := bootstrap.FakeDynamic("documentAttributeSticker", map[string]any{"alt": "x"})
	if err != nil {
		t.Fatal(err)
	}
	stickerDoc, err := bootstrap.FakeDynamic("document", map[string]any{
		"mime_type":      "image/webp",
		"flags":          int32(0),
		"id":             int64(11),
		"access_hash":    int64(22),
		"file_reference": []byte{1, 2, 3},
		"attributes":     []any{stickerAttr},
	})
	if err != nil {
		t.Fatal(err)
	}
	stickerMedia, err := bootstrap.FakeDynamic("messageMediaDocument", map[string]any{
		"flags":    int32(1 << 0),
		"document": stickerDoc,
	})
	if err != nil {
		t.Fatal(err)
	}
	updates = append(updates, mediaUpdate(t, 6, stickerMedia, nil))

	sizes := []any{}
	size, err := bootstrap.FakeDynamic("photoSize", map[string]any{"type": "y", "w": int32(800), "h": int32(600), "size": int32(9000)})
	if err != nil {
		t.Fatal(err)
	}
	sizes = append(sizes, size)
	photo, err := bootstrap.FakeDynamic("photo", map[string]any{"flags": int32(0), "id": int64(55), "access_hash": int64(66), "file_reference": []byte{4, 5}, "sizes": sizes})
	if err != nil {
		t.Fatal(err)
	}
	photoMedia, err := bootstrap.FakeDynamic("messageMediaPhoto", map[string]any{
		"flags":   int32(1<<0) | 1<<3,
		"spoiler": true,
		"photo":   photo,
	})
	if err != nil {
		t.Fatal(err)
	}
	updates = append(updates, mediaUpdate(t, 7, photoMedia, nil))

	poll, err := bootstrap.FakeDynamic("poll", map[string]any{
		"flags":    int32(0),
		"question": tl.Dynamic{Name: "textWithEntities", Fields: map[string]any{"text": "Q?", "entities": []any{}}},
		"answers":  []any{},
		"hash":     int64(0),
	})
	if err != nil {
		t.Fatal(err)
	}
	pollMedia, err := bootstrap.FakeDynamic("messageMediaPoll", map[string]any{
		"flags":   int32(0),
		"poll":    poll,
		"results": tl.Dynamic{Name: "pollResults", Fields: map[string]any{"flags": int32(0)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	updates = append(updates, mediaUpdate(t, 8, pollMedia, nil))

	diceMedia, err := bootstrap.FakeDynamic("messageMediaDice", map[string]any{
		"flags":    int32(0),
		"value":    int32(5),
		"emoticon": "🎲",
	})
	if err != nil {
		t.Fatal(err)
	}
	updates = append(updates, mediaUpdate(t, 9, diceMedia, nil))

	updates = append(updates, mediaUpdate(t, 10, tl.Dynamic{}, map[string]any{"message": "plain text"}))

	state, err := bootstrap.FakeDynamic("updates.state", map[string]any{
		"pts":          int32(11),
		"qts":          int32(0),
		"date":         int32(100),
		"seq":          int32(0),
		"unread_count": int32(0),
	})
	if err != nil {
		t.Fatal(err)
	}
	difference, err := bootstrap.FakeDynamic("updates.difference", map[string]any{
		"other_updates": updates,
		"state":         state,
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := schema.Builtin().Encode(difference)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestMediaWireMatrix(t *testing.T) {
	key := make([]byte, 256)
	for index := range key {
		key[index] = byte(index + 1)
	}
	var salt [8]byte
	salt[0] = 7
	server, err := bootstrap.StartFake(bootstrap.FakeConfig{Handshake: true, AuthKey: key, Salt: salt})
	if err != nil {
		t.Fatal(err)
	}
	server.SetHandler(func(request tl.Dynamic) ([]byte, error) {
		if request.Name == "updates.getState" {
			return pollingInitialPayload(t), nil
		}
		if request.Name == "updates.getDifference" {
			pts := int32(0)
			switch value := request.Fields["pts"].(type) {
			case int32:
				pts = value
			case int64:
				pts = int32(value)
			case int:
				pts = int32(value)
			}
			if pts < 6 {
				return mediaDifferencePayload(t, true), nil
			}
			return mediaDifferencePayload(t, false), nil
		}
		return bootstrap.FakeDefaultResult(request.Name)
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	runCtx, cancelRun := context.WithCancel(context.Background())
	var runDone chan error
	var managed *Managed
	defer func() {
		cancelRun()
		if managed != nil {
			_ = managed.Close()
		}
		_ = server.Close()
		goleak.VerifyNone(t)
	}()

	public, _ := server.PublicKey()
	authResult, err := bootstrap.CreateAuthKeyWithKeys(ctx, server.Addr(), bootstrap.Intermediate, false, 1, []core.RSAPublicKey{public}, rand.Reader)
	if err != nil {
		t.Fatalf("handshake: %v", err)
	}
	defer authResult.Close()

	policy := RetryPolicy{MaxAttempts: 3, Backoff: 20 * time.Millisecond, MaxFloodWait: 3 * time.Second}
	managed, err = NewManaged(configFromAuth(authResult), func(ctx context.Context, value Config) (RPCSession, error) {
		return Dial(ctx, value)
	}, nil, policy)
	if err != nil {
		t.Fatalf("managed: %v", err)
	}

	authorize := tl.Dynamic{Name: "auth.importBotAuthorization", Fields: map[string]any{
		"flags":          int32(0),
		"api_id":         int32(7),
		"api_hash":       "api-hash",
		"bot_auth_token": "token",
	}}
	value, err := managed.Call(ctx, authorize)
	if err != nil || value.Name != "auth.authorization" {
		t.Fatalf("authorize: %v %v", err, value)
	}
	value, err = managed.Call(ctx, tl.Dynamic{Name: "help.getConfig", Fields: map[string]any{}})
	if err != nil || value.Name != "config" {
		t.Fatalf("config: %v %v", err, value)
	}

	entitiesCache := entities.New()
	entitiesCache.Put(entities.Entity{ID: 9, AccessHash: 10, Kind: entities.User})
	state, err := updates.New(updates.Snapshot{})
	if err != nil {
		t.Fatal(err)
	}
	adapter, err := runtime.NewMTProtoAdapter(managed, state, entitiesCache, 100*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	router := runtime.NewRouter()
	var mu sync.Mutex
	kinds := map[runtime.MessageKind]int{}
	mediaInputs := map[string]int{}
	if _, err := router.Handle(0, 0, func(handlerCtx context.Context, update runtime.Update) error {
		message := update.PrimaryMessage()
		if message == nil {
			return nil
		}
		mu.Lock()
		kinds[message.Kind]++
		if media, buildErr := runtime.InputMediaFromMessage(message); buildErr == nil {
			mediaInputs[media.Name]++
		}
		done := len(kinds) >= 5
		mu.Unlock()
		if done {
			cancelRun()
		}
		return nil
	}, runtime.Type(runtime.KindMessage)); err != nil {
		t.Fatalf("router: %v", err)
	}
	bot, err := runtime.NewClient(runtime.WithTransport(runtime.TransportMTProto), runtime.WithMTProto(adapter), runtime.WithRouter(router))
	if err != nil {
		t.Fatalf("bot: %v", err)
	}
	runDone = make(chan error, 1)
	go func() {
		runDone <- bot.Run(runCtx)
	}()

	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		total := 0
		for _, count := range kinds {
			total += count
		}
		snapshot := map[runtime.MessageKind]int{}
		for key, value := range kinds {
			snapshot[key] = value
		}
		mu.Unlock()
		if total >= 5 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("media updates not delivered: %v", snapshot)
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	finalKinds := map[runtime.MessageKind]int{}
	for key, value := range kinds {
		finalKinds[key] = value
	}
	finalInputs := map[string]int{}
	for key, value := range mediaInputs {
		finalInputs[key] = value
	}
	mu.Unlock()

	cancelRun()
	select {
	case <-runDone:
	case <-time.After(3 * time.Second):
		t.Fatal("run did not stop")
	}

	for _, kind := range []runtime.MessageKind{runtime.KindSticker, runtime.KindPhoto, runtime.KindPoll, runtime.KindDice, runtime.KindText} {
		if finalKinds[kind] != 1 {
			t.Fatalf("kind %s count %d (all %v)", kind, finalKinds[kind], finalKinds)
		}
	}
	for _, name := range []string{"inputMediaDocument", "inputMediaPhoto", "inputMediaPoll", "inputMediaDice"} {
		if finalInputs[name] != 1 {
			t.Fatalf("input %s count %d (all %v)", name, finalInputs[name], finalInputs)
		}
	}
}

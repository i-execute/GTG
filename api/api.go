package api

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"github.com/i-execute/GTG/internal/mask"
	"math"
	"strings"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/tl"
)

var ErrAPI = errors.New("gtg: invalid API request")

type Invoker interface {
	Call(context.Context, tl.Dynamic) (tl.Dynamic, error)
}

type Client struct {
	invoke   Invoker
	entities *entities.Cache
}

func New(invoke Invoker) (*Client, error) {
	return NewWithEntities(invoke, nil)
}

func NewWithEntities(invoke Invoker, cache *entities.Cache) (*Client, error) {
	if invoke == nil {
		return nil, ErrAPI
	}
	return &Client{invoke: invoke, entities: cache}, nil
}

func EscapeMarkdownV2(value string) string {
	return strings.NewReplacer("_", "\\_", "*", "\\*", "[", "\\[", "]", "\\]", "(", "\\(", ")", "\\)", "~", "\\~", "`", "\\`", ">", "\\>", "#", "\\#", "+", "\\+", "-", "\\-", "=", "\\=", "|", "\\|", "{", "\\{", "}", "\\}", ".", "\\.", "!", "\\!").Replace(value)
}

func (x *Client) GetMe(ctx context.Context) (tl.Dynamic, error) {
	if x == nil || x.invoke == nil {
		return tl.Dynamic{}, ErrAPI
	}
	return x.invoke.Call(ctx, tl.Dynamic{
		Name: mask.UsersGetUsers.String(),
		Fields: map[string]any{
			"id": []any{tl.Dynamic{Name: "inputUserSelf", Fields: map[string]any{}}},
		},
	})
}

func (x *Client) SendSaved(ctx context.Context, text string) (tl.Dynamic, error) {
	return x.send(ctx, tl.Dynamic{Name: "inputPeerSelf", Fields: map[string]any{}}, text)
}

func (x *Client) cachedPeer(id int64) (tl.Dynamic, error) {
	entity, err := x.entities.ResolveID(id)
	if errors.Is(err, entities.ErrAmbiguousPeer) {
		return tl.Dynamic{}, errors.Join(ErrAPI, err)
	}
	if err != nil {
		return tl.Dynamic{}, ErrAPI
	}
	peer, err := entities.InputPeer(entity)
	if err != nil {
		return tl.Dynamic{}, ErrAPI
	}
	return peer, nil
}

func (x *Client) SendTo(ctx context.Context, id int64, text string) (tl.Dynamic, error) {
	if x == nil || x.entities == nil {
		return tl.Dynamic{}, ErrAPI
	}
	peer, err := x.cachedPeer(id)
	if err != nil {
		return tl.Dynamic{}, err
	}
	return x.send(ctx, peer, text)
}

func (x *Client) SendToUsername(ctx context.Context, username, text string) (tl.Dynamic, error) {
	if x == nil || x.entities == nil {
		return tl.Dynamic{}, ErrAPI
	}
	value, lookupErr := x.entities.ResolveUsername(username)
	if errors.Is(lookupErr, entities.ErrAmbiguousPeer) {
		return tl.Dynamic{}, errors.Join(ErrAPI, lookupErr)
	}
	var peer tl.Dynamic
	var err error
	if lookupErr == nil {
		peer, err = entities.InputPeer(value)
	}
	if lookupErr != nil || err != nil {
		peer, err = x.ResolveUsername(ctx, username)
		if err != nil {
			return tl.Dynamic{}, err
		}
	}
	return x.send(ctx, peer, text)
}

func (x *Client) EditMessage(ctx context.Context, id int64, messageID int32, text string) (tl.Dynamic, error) {
	if x == nil || x.invoke == nil || x.entities == nil || messageID <= 0 || text == "" {
		return tl.Dynamic{}, ErrAPI
	}
	peer, err := x.cachedPeer(id)
	if err != nil {
		return tl.Dynamic{}, err
	}
	return x.invoke.Call(ctx, tl.Dynamic{
		Name: mask.MessagesEditMessage.String(),
		Fields: map[string]any{
			"peer":    peer,
			"id":      messageID,
			"message": text,
		},
	})
}

func (x *Client) DeleteMessages(ctx context.Context, revoke bool, messageIDs ...int32) (tl.Dynamic, error) {
	if x == nil || x.invoke == nil || len(messageIDs) == 0 {
		return tl.Dynamic{}, ErrAPI
	}
	ids := make([]any, len(messageIDs))
	for i, id := range messageIDs {
		ids[i] = id
	}
	fields := map[string]any{"id": ids}
	if revoke {
		fields["revoke"] = true
	}
	return x.invoke.Call(ctx, tl.Dynamic{Name: mask.MessagesDeleteMessages.String(), Fields: fields})
}

func (x *Client) ResolveUsername(ctx context.Context, username string) (tl.Dynamic, error) {
	if x == nil || x.invoke == nil || x.entities == nil || strings.TrimSpace(username) == "" {
		return tl.Dynamic{}, ErrAPI
	}
	value, err := x.invoke.Call(ctx, tl.Dynamic{
		Name:   mask.ContactsResolveUsername.String(),
		Fields: map[string]any{"flags": int32(0), "username": username},
	})
	if err != nil {
		return tl.Dynamic{}, err
	}
	if value.Name != "contacts.resolvedPeer" {
		return tl.Dynamic{}, ErrAPI
	}
	target, ok := value.Fields["peer"].(tl.Dynamic)
	if !ok {
		return tl.Dynamic{}, ErrAPI
	}
	var kind entities.Kind
	var key string
	switch target.Name {
	case "peerUser":
		kind, key = entities.User, "user_id"
	case "peerChat":
		kind, key = entities.Chat, "chat_id"
	case "peerChannel":
		kind, key = entities.Channel, "channel_id"
	default:
		return tl.Dynamic{}, ErrAPI
	}
	id, ok := target.Fields[key].(int64)
	if !ok || id <= 0 {
		return tl.Dynamic{}, ErrAPI
	}
	if err := x.entities.Ingest(value); err != nil {
		return tl.Dynamic{}, err
	}
	entity, ok := x.entities.GetKind(kind, id)
	if !ok {
		return tl.Dynamic{}, ErrAPI
	}
	peer, err := entities.InputPeer(entity)
	if err != nil {
		return tl.Dynamic{}, ErrAPI
	}
	return peer, nil
}

func (x *Client) SavedHistory(ctx context.Context, offsetID, limit int) (tl.Dynamic, error) {
	if x == nil || x.invoke == nil || offsetID < 0 || offsetID > math.MaxInt32 || limit < 1 || limit > 100 {
		return tl.Dynamic{}, ErrAPI
	}
	return x.invoke.Call(ctx, tl.Dynamic{
		Name: mask.MessagesGetHistory.String(),
		Fields: map[string]any{
			"peer":        tl.Dynamic{Name: "inputPeerSelf", Fields: map[string]any{}},
			"offset_id":   int32(offsetID),
			"offset_date": int32(0),
			"add_offset":  int32(0),
			"limit":       int32(limit),
			"max_id":      int32(0),
			"min_id":      int32(0),
			"hash":        int64(0),
		},
	})
}

func (x *Client) Dialogs(ctx context.Context, limit int) (tl.Dynamic, error) {
	if x == nil || x.invoke == nil || limit < 1 || limit > 100 {
		return tl.Dynamic{}, ErrAPI
	}
	return x.invoke.Call(ctx, tl.Dynamic{
		Name: mask.MessagesGetDialogs.String(),
		Fields: map[string]any{
			"flags":       int32(0),
			"offset_date": int32(0),
			"offset_id":   int32(0),
			"offset_peer": tl.Dynamic{Name: "inputPeerEmpty", Fields: map[string]any{}},
			"limit":       int32(limit),
			"hash":        int64(0),
		},
	})
}

func (x *Client) send(ctx context.Context, peer tl.Dynamic, text string) (tl.Dynamic, error) {
	if x == nil || x.invoke == nil || peer.Name == "" || text == "" {
		return tl.Dynamic{}, ErrAPI
	}
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return tl.Dynamic{}, err
	}
	randomID := int64(binary.LittleEndian.Uint64(raw[:]))
	clear(raw[:])
	return x.invoke.Call(ctx, tl.Dynamic{
		Name: mask.MessagesSendMessage.String(),
		Fields: map[string]any{
			"flags":     int32(0),
			"peer":      peer,
			"message":   text,
			"random_id": randomID,
		},
	})
}

func clear(value []byte) {
	for index := range value {
		value[index] = 0
	}
}

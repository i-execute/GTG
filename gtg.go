package gtg

import (
	"context"
	"errors"
	"math"
	"strings"

	"github.com/i-execute/GTG/botapi"
	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/runtime"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/views"
)

var ErrConfig = errors.New("gtg: client configuration rejected")

type Transport uint8

const (
	MTProto Transport = 1
	BotAPI  Transport = 2
)

// Caller is the dynamic-first MTProto RPC interface implemented by both
// *client.Client and *client.Managed.
type Caller interface {
	CallObject(context.Context, *tlpack.Object) (*client.ObjectResult, error)
	InvokeAny(context.Context, string, client.Params) (*client.ObjectResult, error)
	ActiveRegistry() *tlpack.Registry
	Close() error
}

type BotOption func(*botConfig) error
type UserOption func(*userConfig) error

type botConfig struct {
	strictFormatting bool
	entities         *entities.Cache
	caller           Caller
	botAPI           *botapi.Client
	transport        Transport
	token            string
	apiID            int
	apiHash          string
}

type userConfig struct {
	strictFormatting bool
	entities         *entities.Cache
	caller           Caller
}

type Bot struct {
	strictFormatting bool
	entities         *entities.Cache
	transport        Transport
	caller           Caller
	botAPI           *botapi.Client
	token            string
	apiID            int
	apiHash          string
}

type User struct {
	strictFormatting bool
	entities         *entities.Cache
	caller           Caller
}

func WithTransport(value Transport) BotOption {
	return func(config *botConfig) error {
		if value != MTProto && value != BotAPI {
			return ErrConfig
		}
		config.transport = value
		return nil
	}
}

func WithMTProto(value Caller) BotOption {
	return func(config *botConfig) error {
		if value == nil {
			return ErrConfig
		}
		config.caller = value
		return nil
	}
}

func WithBotAPI(value *botapi.Client) BotOption {
	return func(config *botConfig) error {
		if value == nil {
			return ErrConfig
		}
		config.botAPI = value
		return nil
	}
}

func WithBotToken(value string) BotOption {
	return func(config *botConfig) error {
		if value == "" || strings.ContainsAny(value, " \t\r\n") {
			return ErrConfig
		}
		config.token = value
		return nil
	}
}

func WithAPI(identifier int, hash string) BotOption {
	return func(config *botConfig) error {
		if identifier <= 0 || identifier > math.MaxInt32 || hash == "" {
			return ErrConfig
		}
		config.apiID = identifier
		config.apiHash = hash
		return nil
	}
}

// WithBotStrictFormatting rejects native formatting fields unavailable in the
// active MTProto registry instead of stripping them while sending or editing.
func WithBotStrictFormatting() BotOption {
	return func(c *botConfig) error { c.strictFormatting = true; return nil }
}

func WithUserStrictFormatting() UserOption {
	return func(c *userConfig) error { c.strictFormatting = true; return nil }
}

func WithBotEntityCache(cache *entities.Cache) BotOption {
	return func(c *botConfig) error {
		if cache == nil {
			return ErrConfig
		}
		c.entities = cache
		return nil
	}
}
func WithUserEntityCache(cache *entities.Cache) UserOption {
	return func(c *userConfig) error {
		if cache == nil {
			return ErrConfig
		}
		c.entities = cache
		return nil
	}
}

func WithUserMTProto(value Caller) UserOption {
	return func(config *userConfig) error {
		if value == nil {
			return ErrConfig
		}
		config.caller = value
		return nil
	}
}

func NewBot(options ...BotOption) (*Bot, error) {
	config := botConfig{}
	for _, option := range options {
		if option == nil {
			return nil, ErrConfig
		}
		if err := option(&config); err != nil {
			return nil, err
		}
	}
	switch config.transport {
	case MTProto:
		if config.caller == nil || config.token == "" || config.apiID <= 0 || config.apiHash == "" {
			return nil, ErrConfig
		}
	case BotAPI:
		if config.botAPI == nil {
			if config.token == "" {
				return nil, ErrConfig
			}
			bc, err := botapi.New(config.token)
			if err != nil {
				return nil, err
			}
			config.botAPI = bc
		}
	default:
		return nil, ErrConfig
	}
	return &Bot{
		strictFormatting: config.strictFormatting, entities: config.entities, transport: config.transport,
		caller:  config.caller,
		botAPI:  config.botAPI,
		token:   config.token,
		apiID:   config.apiID,
		apiHash: config.apiHash,
	}, nil
}

func NewUser(options ...UserOption) (*User, error) {
	config := userConfig{}
	for _, option := range options {
		if option == nil {
			return nil, ErrConfig
		}
		if err := option(&config); err != nil {
			return nil, err
		}
	}
	if config.caller == nil {
		return nil, ErrConfig
	}
	return &User{strictFormatting: config.strictFormatting, caller: config.caller, entities: config.entities}, nil
}

func (x *Bot) registry() *tlpack.Registry {
	if x != nil && x.caller != nil {
		if reg := x.caller.ActiveRegistry(); reg != nil {
			return reg
		}
	}
	return schema.BuiltinRegistry()
}

func (x *User) registry() *tlpack.Registry {
	if x != nil && x.caller != nil {
		if reg := x.caller.ActiveRegistry(); reg != nil {
			return reg
		}
	}
	return schema.BuiltinRegistry()
}

// Authorize imports the bot token over MTProto, or validates the Bot API token
// via getMe when running on BotAPI transport.
func (x *Bot) Authorize(ctx context.Context) (*client.ObjectResult, error) {
	if x == nil || ctx == nil {
		return nil, ErrConfig
	}
	if x.transport == BotAPI {
		if x.botAPI == nil {
			return nil, ErrConfig
		}
		_, err := x.botAPI.Call(ctx, "getMe", botapi.Params{})
		return nil, err
	}
	if x.transport != MTProto || x.caller == nil || x.apiID <= 0 || x.apiID > math.MaxInt32 || x.apiHash == "" || x.token == "" {
		return nil, ErrConfig
	}
	req, err := views.AuthImportBotAuthorization(x.registry(), int32(x.apiID), x.apiHash, x.token)
	if err != nil {
		return nil, err
	}
	return x.caller.CallObject(ctx, req)
}

func (x *Bot) GetMe(ctx context.Context) (*client.ObjectResult, error) {
	if x == nil || ctx == nil || x.caller == nil {
		return nil, ErrConfig
	}
	req, err := selfRequest(x.registry())
	if err != nil {
		return nil, err
	}
	return x.caller.CallObject(ctx, req)
}

func (x *Bot) GetMeBotAPI(ctx context.Context) (botapi.Object, error) {
	if x == nil || ctx == nil || x.botAPI == nil {
		return nil, ErrConfig
	}
	res, err := x.botAPI.Call(ctx, "getMe", botapi.Params{})
	if err != nil {
		return nil, err
	}
	return res.Object()
}

func (x *User) GetMe(ctx context.Context) (*client.ObjectResult, error) {
	if x == nil || ctx == nil || x.caller == nil {
		return nil, ErrConfig
	}
	req, err := selfRequest(x.registry())
	if err != nil {
		return nil, err
	}
	return x.caller.CallObject(ctx, req)
}

func (x *User) GetMeUser(ctx context.Context) (views.User, error) {
	res, err := x.GetMe(ctx)
	if err != nil {
		return views.User{}, err
	}
	list := res.List()
	if len(list) == 0 {
		return views.User{}, client.ErrRPC
	}
	obj, ok := list[0].Object()
	if !ok {
		return views.User{}, client.ErrRPC
	}
	user, ok := views.UserOf(obj)
	if !ok {
		return views.User{}, client.ErrRPC
	}
	return user, nil
}

func selfRequest(reg *tlpack.Registry) (*tlpack.Object, error) {
	self, err := views.InputUserSelf(reg)
	if err != nil {
		return nil, err
	}
	return views.UsersGetUsers(reg, self)
}

func (x *Bot) Call(ctx context.Context, req *tlpack.Object) (*client.ObjectResult, error) {
	if x == nil || req == nil || x.caller == nil {
		return nil, ErrConfig
	}
	return x.caller.CallObject(ctx, req)
}

func (x *Bot) Invoke(ctx context.Context, method string, params client.Params) (*client.ObjectResult, error) {
	if x == nil || method == "" || x.caller == nil {
		return nil, ErrConfig
	}
	return x.caller.InvokeAny(ctx, method, params)
}

func (x *Bot) CallBotAPI(ctx context.Context, method string, params botapi.Params) (botapi.Result, error) {
	if x == nil || method == "" || x.botAPI == nil {
		return botapi.Result{}, ErrConfig
	}
	return x.botAPI.Call(ctx, method, params)
}

func (x *User) Call(ctx context.Context, req *tlpack.Object) (*client.ObjectResult, error) {
	if x == nil || req == nil || x.caller == nil {
		return nil, ErrConfig
	}
	return x.caller.CallObject(ctx, req)
}

func (x *User) Invoke(ctx context.Context, method string, params client.Params) (*client.ObjectResult, error) {
	if x == nil || method == "" || x.caller == nil {
		return nil, ErrConfig
	}
	return x.caller.InvokeAny(ctx, method, params)
}

func messageEntities(reg *tlpack.Registry, text runtime.FormattedText, cache *entities.Cache, strict bool) ([]tlpack.Value, error) {
	entities, err := text.MTProtoEntitiesWithCache(cache)
	if err != nil || len(entities) == 0 {
		return nil, err
	}
	result := make([]tlpack.Value, 0, len(entities))
	convert := tlpack.DynamicToObject
	if strict {
		convert = tlpack.DynamicToObjectStrict
	}
	for _, entity := range entities {
		obj, err := convert(reg, entity)
		if err != nil {
			return nil, err
		}
		result = append(result, tlpack.VObject(obj))
	}
	return result, nil
}

func (x *Bot) Send(ctx context.Context, peer *tlpack.Object, text runtime.FormattedText) (*client.ObjectResult, error) {
	if x == nil || peer == nil || text.Text == "" || x.caller == nil {
		return nil, ErrConfig
	}
	reg := x.registry()
	entities, err := messageEntities(reg, text, x.entities, x.strictFormatting)
	if err != nil {
		return nil, err
	}
	req, err := views.MessagesSendMessage(reg, peer, text.Text, views.SendMessageOptions{Entities: entities})
	if err != nil {
		return nil, err
	}
	return x.caller.CallObject(ctx, req)
}

func (x *Bot) Edit(ctx context.Context, peer *tlpack.Object, messageID int32, text runtime.FormattedText) (*client.ObjectResult, error) {
	if x == nil || peer == nil || messageID <= 0 || text.Text == "" || x.caller == nil {
		return nil, ErrConfig
	}
	reg := x.registry()
	entities, err := messageEntities(reg, text, x.entities, x.strictFormatting)
	if err != nil {
		return nil, err
	}
	req, err := views.MessagesEditMessage(reg, peer, messageID, text.Text, entities)
	if err != nil {
		return nil, err
	}
	return x.caller.CallObject(ctx, req)
}

func (x *Bot) Delete(ctx context.Context, revoke bool, messageIDs ...int32) (*client.ObjectResult, error) {
	if x == nil || len(messageIDs) == 0 || x.caller == nil {
		return nil, ErrConfig
	}
	req, err := views.MessagesDeleteMessages(x.registry(), revoke, messageIDs...)
	if err != nil {
		return nil, err
	}
	return x.caller.CallObject(ctx, req)
}

func (x *User) Send(ctx context.Context, peer *tlpack.Object, text runtime.FormattedText) (*client.ObjectResult, error) {
	if x == nil || peer == nil || text.Text == "" || x.caller == nil {
		return nil, ErrConfig
	}
	reg := x.registry()
	entities, err := messageEntities(reg, text, x.entities, x.strictFormatting)
	if err != nil {
		return nil, err
	}
	req, err := views.MessagesSendMessage(reg, peer, text.Text, views.SendMessageOptions{Entities: entities})
	if err != nil {
		return nil, err
	}
	return x.caller.CallObject(ctx, req)
}

func (x *User) SendSaved(ctx context.Context, text runtime.FormattedText) (*client.ObjectResult, error) {
	if x == nil || text.Text == "" || x.caller == nil {
		return nil, ErrConfig
	}
	peer, err := views.InputPeerSelf(x.registry())
	if err != nil {
		return nil, err
	}
	return x.Send(ctx, peer, text)
}

func (x *Bot) Close() error {
	if x == nil {
		return nil
	}
	var httpErr error
	if x.botAPI != nil {
		httpErr = x.botAPI.Close()
	}
	if x.caller != nil {
		return errors.Join(httpErr, x.caller.Close())
	}
	return httpErr
}

func (x *User) Close() error {
	if x == nil || x.caller == nil {
		return nil
	}
	return x.caller.Close()
}

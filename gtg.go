package gtg

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"strings"

	"github.com/i-execute/GTG/runtime"
	core "github.com/i-execute/GTG/telegram/tltyped"
	"github.com/i-execute/GTG/telegram/typed"
	"github.com/i-execute/GTG/telegram/typed/auth"
	"github.com/i-execute/GTG/telegram/typed/base00"
	"github.com/i-execute/GTG/telegram/typed/messages01"
	"github.com/i-execute/GTG/telegram/typed/users"
)

var ErrConfig = errors.New("gtg: client configuration rejected")

type Transport uint8

const MTProto Transport = 1

type TypedCaller interface {
	CallTyped(context.Context, typed.Value) (typed.Value, error)
	Close() error
}

type BotOption func(*botConfig) error
type UserOption func(*userConfig) error

type botConfig struct {
	caller    TypedCaller
	transport Transport
	token     string
	apiID     int
	apiHash   string
}

type userConfig struct{ caller TypedCaller }

type Bot struct {
	caller  TypedCaller
	token   string
	apiID   int
	apiHash string
}

type User struct{ caller TypedCaller }

func WithTransport(value Transport) BotOption {
	return func(config *botConfig) error {
		if value != MTProto {
			return ErrConfig
		}
		config.transport = value
		return nil
	}
}

func WithMTProto(value TypedCaller) BotOption {
	return func(config *botConfig) error {
		if value == nil {
			return ErrConfig
		}
		config.caller = value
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
		if identifier <= 0 || hash == "" {
			return ErrConfig
		}
		config.apiID = identifier
		config.apiHash = hash
		return nil
	}
}

func WithUserMTProto(value TypedCaller) UserOption {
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
	if config.transport != MTProto || config.caller == nil || config.token == "" || config.apiID <= 0 || config.apiHash == "" {
		return nil, ErrConfig
	}
	return &Bot{caller: config.caller, token: config.token, apiID: config.apiID, apiHash: config.apiHash}, nil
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
	return &User{caller: config.caller}, nil
}

func (x *Bot) Authorize(ctx context.Context) (typed.Value, error) {
	if x == nil || ctx == nil {
		return nil, ErrConfig
	}
	return x.caller.CallTyped(ctx, &auth.MethodAuthImportBotAuthorization_67A3FF2C{FApiId2: int32(x.apiID), FApiHash3: core.String(x.apiHash), FBotAuthToken4: core.String(x.token)})
}

func (x *Bot) GetMe(ctx context.Context) (typed.Value, error) {
	if x == nil || ctx == nil {
		return nil, ErrConfig
	}
	return x.caller.CallTyped(ctx, selfRequest())
}

func (x *User) GetMe(ctx context.Context) (typed.Value, error) {
	if x == nil || ctx == nil {
		return nil, ErrConfig
	}
	return x.caller.CallTyped(ctx, selfRequest())
}

func selfRequest() typed.Value {
	return &users.MethodUsersGetUsers_0D91A548{FId1: []core.Value{&base00.ConstructorInputUserSelf_F7C1B13F{}}}
}

func (x *Bot) Call(ctx context.Context, value typed.Value) (typed.Value, error) {
	if x == nil || value == nil {
		return nil, ErrConfig
	}
	return x.caller.CallTyped(ctx, value)
}

func (x *User) Call(ctx context.Context, value typed.Value) (typed.Value, error) {
	if x == nil || value == nil {
		return nil, ErrConfig
	}
	return x.caller.CallTyped(ctx, value)
}

func (x *Bot) Send(ctx context.Context, peer typed.Value, text runtime.FormattedText) (typed.Value, error) {
	if x == nil || peer == nil || text.Text == "" {
		return nil, ErrConfig
	}
	var value [8]byte
	if _, err := rand.Read(value[:]); err != nil {
		return nil, err
	}
	return x.Call(ctx, &messages01.MethodMessagesSendMessage_FEF48F62{FPeer10: peer, FMessage12: core.String(text.Text), FRandomId13: int64(binary.LittleEndian.Uint64(value[:]))})
}

func (x *Bot) Close() error {
	if x == nil || x.caller == nil {
		return nil
	}
	return x.caller.Close()
}

func (x *User) Close() error {
	if x == nil || x.caller == nil {
		return nil
	}
	return x.caller.Close()
}

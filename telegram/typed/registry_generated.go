package typed

import (
	core "github.com/i-execute/GTG/telegram/tltyped"
	account "github.com/i-execute/GTG/telegram/typed/account"
	aicompose "github.com/i-execute/GTG/telegram/typed/aicompose"
	auth "github.com/i-execute/GTG/telegram/typed/auth"
	base00 "github.com/i-execute/GTG/telegram/typed/base00"
	base01 "github.com/i-execute/GTG/telegram/typed/base01"
	base02 "github.com/i-execute/GTG/telegram/typed/base02"
	base03 "github.com/i-execute/GTG/telegram/typed/base03"
	base04 "github.com/i-execute/GTG/telegram/typed/base04"
	base05 "github.com/i-execute/GTG/telegram/typed/base05"
	base06 "github.com/i-execute/GTG/telegram/typed/base06"
	base07 "github.com/i-execute/GTG/telegram/typed/base07"
	base08 "github.com/i-execute/GTG/telegram/typed/base08"
	bots "github.com/i-execute/GTG/telegram/typed/bots"
	channels "github.com/i-execute/GTG/telegram/typed/channels"
	chatlists "github.com/i-execute/GTG/telegram/typed/chatlists"
	communities "github.com/i-execute/GTG/telegram/typed/communities"
	contacts "github.com/i-execute/GTG/telegram/typed/contacts"
	ephemeral "github.com/i-execute/GTG/telegram/typed/ephemeral"
	folders "github.com/i-execute/GTG/telegram/typed/folders"
	fragment "github.com/i-execute/GTG/telegram/typed/fragment"
	help "github.com/i-execute/GTG/telegram/typed/help"
	hot "github.com/i-execute/GTG/telegram/typed/hot"
	langpack "github.com/i-execute/GTG/telegram/typed/langpack"
	messages00 "github.com/i-execute/GTG/telegram/typed/messages00"
	messages01 "github.com/i-execute/GTG/telegram/typed/messages01"
	payments "github.com/i-execute/GTG/telegram/typed/payments"
	phone "github.com/i-execute/GTG/telegram/typed/phone"
	photos "github.com/i-execute/GTG/telegram/typed/photos"
	premium "github.com/i-execute/GTG/telegram/typed/premium"
	smsjobs "github.com/i-execute/GTG/telegram/typed/smsjobs"
	stats "github.com/i-execute/GTG/telegram/typed/stats"
	stickers "github.com/i-execute/GTG/telegram/typed/stickers"
	storage "github.com/i-execute/GTG/telegram/typed/storage"
	stories "github.com/i-execute/GTG/telegram/typed/stories"
	toncenter "github.com/i-execute/GTG/telegram/typed/toncenter"
	updates "github.com/i-execute/GTG/telegram/typed/updates"
	upload "github.com/i-execute/GTG/telegram/typed/upload"
	users "github.com/i-execute/GTG/telegram/typed/users"
	wallet "github.com/i-execute/GTG/telegram/typed/wallet"
	"github.com/i-execute/GTG/tl"
)

type Value = core.Value
type Unknown = core.Unknown
type Limits = core.Limits
type Registry = core.Registry

func DefaultLimits() Limits { return core.DefaultLimits() }

func NewRegistry(limits Limits) (*Registry, error) {
	result, err := core.NewRegistry(limits)
	if err != nil {
		return nil, err
	}
	if err := account.Register(result); err != nil {
		return nil, err
	}
	if err := aicompose.Register(result); err != nil {
		return nil, err
	}
	if err := auth.Register(result); err != nil {
		return nil, err
	}
	if err := base00.Register(result); err != nil {
		return nil, err
	}
	if err := base01.Register(result); err != nil {
		return nil, err
	}
	if err := base02.Register(result); err != nil {
		return nil, err
	}
	if err := base03.Register(result); err != nil {
		return nil, err
	}
	if err := base04.Register(result); err != nil {
		return nil, err
	}
	if err := base05.Register(result); err != nil {
		return nil, err
	}
	if err := base06.Register(result); err != nil {
		return nil, err
	}
	if err := base07.Register(result); err != nil {
		return nil, err
	}
	if err := base08.Register(result); err != nil {
		return nil, err
	}
	if err := bots.Register(result); err != nil {
		return nil, err
	}
	if err := channels.Register(result); err != nil {
		return nil, err
	}
	if err := chatlists.Register(result); err != nil {
		return nil, err
	}
	if err := communities.Register(result); err != nil {
		return nil, err
	}
	if err := contacts.Register(result); err != nil {
		return nil, err
	}
	if err := ephemeral.Register(result); err != nil {
		return nil, err
	}
	if err := folders.Register(result); err != nil {
		return nil, err
	}
	if err := fragment.Register(result); err != nil {
		return nil, err
	}
	if err := help.Register(result); err != nil {
		return nil, err
	}
	if err := hot.Register(result); err != nil {
		return nil, err
	}
	if err := langpack.Register(result); err != nil {
		return nil, err
	}
	if err := messages00.Register(result); err != nil {
		return nil, err
	}
	if err := messages01.Register(result); err != nil {
		return nil, err
	}
	if err := payments.Register(result); err != nil {
		return nil, err
	}
	if err := phone.Register(result); err != nil {
		return nil, err
	}
	if err := photos.Register(result); err != nil {
		return nil, err
	}
	if err := premium.Register(result); err != nil {
		return nil, err
	}
	if err := smsjobs.Register(result); err != nil {
		return nil, err
	}
	if err := stats.Register(result); err != nil {
		return nil, err
	}
	if err := stickers.Register(result); err != nil {
		return nil, err
	}
	if err := storage.Register(result); err != nil {
		return nil, err
	}
	if err := stories.Register(result); err != nil {
		return nil, err
	}
	if err := toncenter.Register(result); err != nil {
		return nil, err
	}
	if err := updates.Register(result); err != nil {
		return nil, err
	}
	if err := upload.Register(result); err != nil {
		return nil, err
	}
	if err := users.Register(result); err != nil {
		return nil, err
	}
	if err := wallet.Register(result); err != nil {
		return nil, err
	}
	return result, nil
}

func EncodeDynamicCall(schema *tl.Schema, name string, fields map[string]any) ([]byte, error) {
	return schema.Encode(tl.Dynamic{Name: name, Fields: fields})
}

func DecodeDynamicCall(schema *tl.Schema, data []byte, borrowed bool) (tl.Dynamic, *tl.Unknown, error) {
	if borrowed {
		return schema.DecodeZeroCopy(data)
	}
	return schema.Decode(data)
}

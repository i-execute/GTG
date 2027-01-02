package runtime

import (
	"context"
	"fmt"
	"strings"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

var ErrSchemaBindingRequired = fmt.Errorf("%w: a transport exposing ActiveSchema must implement BindSchema before sending", ErrMTProto)

type schemaBoundCaller interface {
	BindSchema() (*tl.Schema, func(context.Context, tl.Dynamic) (tl.Dynamic, error))
}

func (x *MTProtoAdapter) outbound(ctx context.Context) (*tl.Schema, func(context.Context, tl.Dynamic) (tl.Dynamic, error), error) {
	if x == nil || x.caller == nil || ctx == nil {
		return nil, nil, ErrMTProto
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if b, ok := x.caller.(schemaBoundCaller); ok {
		active, send := b.BindSchema()
		if active == nil || send == nil {
			return nil, nil, ErrMTProto
		}
		return active, send, nil
	}
	if _, ok := x.caller.(interface{ ActiveSchema() *tl.Schema }); ok {
		return nil, nil, ErrSchemaBindingRequired
	}
	return schema.Builtin(), x.caller.Call, nil
}

func (x *MTProtoAdapter) sendChecked(ctx context.Context, q tl.Dynamic) (tl.Dynamic, error) {
	active, send, err := x.outbound(ctx)
	if err != nil {
		return tl.Dynamic{}, err
	}
	return checkedOutbound(ctx, active, send, q)
}

func scalarTextReply(active *tl.Schema, method string) bool {
	d, ok := active.Declaration(method)
	if !ok {
		return false
	}
	legacy := false
	for _, f := range d.Fields {
		switch f.Name {
		case "reply_to":
			return false
		case "reply_to_msg_id":
			legacy = f.Flag >= 0 && strings.HasSuffix(f.Type, "?int")
		}
	}
	return legacy
}

func checkedOutbound(ctx context.Context, active *tl.Schema, send func(context.Context, tl.Dynamic) (tl.Dynamic, error), q tl.Dynamic) (tl.Dynamic, error) {
	checked, err := checkedMediaRequest(active, q)
	if err != nil {
		return tl.Dynamic{}, fmt.Errorf("%w: %w", ErrMTProto, err)
	}
	return send(ctx, checked)
}

func (x *MTProtoAdapter) CopyMedia(ctx context.Context, chatID int64, message *Message, randomID int64) (tl.Dynamic, error) {
	active, send, e := x.outbound(ctx)
	if e != nil {
		return tl.Dynamic{}, e
	}
	if x.cache == nil {
		return tl.Dynamic{}, ErrMTProto
	}
	to, ok := x.cache.PeerByMarkedID(chatID)
	if !ok {
		return tl.Dynamic{}, entities.ErrEntity
	}
	q, e := BuildSendMediaRequestWithSchema(to, message, randomID, x.cache, active)
	if e != nil {
		return tl.Dynamic{}, e
	}
	return send(ctx, q)
}

func (x *MTProtoAdapter) CopyAlbum(ctx context.Context, chatID int64, messages []Message, randomIDs []int64) (tl.Dynamic, error) {
	active, send, e := x.outbound(ctx)
	if e != nil {
		return tl.Dynamic{}, e
	}
	if x.cache == nil {
		return tl.Dynamic{}, ErrMTProto
	}
	to, ok := x.cache.PeerByMarkedID(chatID)
	if !ok {
		return tl.Dynamic{}, entities.ErrEntity
	}
	q, e := BuildMultiMediaRequestWithSchema(to, messages, randomIDs, x.cache, active)
	if e != nil {
		return tl.Dynamic{}, e
	}
	return send(ctx, q)
}

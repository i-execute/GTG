package client

import (
	"context"
	"fmt"

	"github.com/i-execute/GTG/tl"
)

var ErrSchemaChanged = fmt.Errorf("%w: schema changed; rebuild the request", ErrParam)
var ErrSchemaBindingUnsupported = fmt.Errorf("%w: session does not support schema-bound calls", ErrParam)

func (x *Client) BindSchema() (*tl.Schema, func(context.Context, tl.Dynamic) (tl.Dynamic, error)) {
	snap := x.currentSnapshot().SchemaSnapshot
	return snap.Schema, func(ctx context.Context, req tl.Dynamic) (tl.Dynamic, error) {
		return x.callAtSchema(ctx, &snap, req)
	}
}

func (x *Managed) BindSchema() (*tl.Schema, func(context.Context, tl.Dynamic) (tl.Dynamic, error)) {
	snap := x.currentSnapshot().SchemaSnapshot
	return snap.Schema, func(ctx context.Context, req tl.Dynamic) (tl.Dynamic, error) {
		if x == nil || ctx == nil || x.closed.Load() {
			return tl.Dynamic{}, ErrLifecycle
		}
		if err := ctx.Err(); err != nil {
			return tl.Dynamic{}, err
		}
		if x.currentSnapshot().SchemaSnapshot != snap {
			return tl.Dynamic{}, ErrSchemaChanged
		}
		return managedCall(x, ctx, func(ctx context.Context, s RPCSession) (tl.Dynamic, error) {
			if x.currentSnapshot().SchemaSnapshot != snap {
				return tl.Dynamic{}, ErrSchemaChanged
			}
			if c, ok := s.(*Client); ok {
				local := c.currentSnapshot().SchemaSnapshot
				if local.Schema != snap.Schema || local.Registry != snap.Registry || local.Layer != snap.Layer {
					return tl.Dynamic{}, ErrSchemaChanged
				}
				return c.callAtSchema(ctx, &local, req)
			}
			if b, ok := s.(interface {
				BindSchema() (*tl.Schema, func(context.Context, tl.Dynamic) (tl.Dynamic, error))
			}); ok {
				active, send := b.BindSchema()
				if active != snap.Schema || send == nil {
					return tl.Dynamic{}, ErrSchemaChanged
				}
				if _, e := active.EncodedSizeStrict(req); e != nil {
					return tl.Dynamic{}, fmt.Errorf("%w: %w", ErrParam, e)
				}
				return send(ctx, req)
			}
			return tl.Dynamic{}, ErrSchemaBindingUnsupported
		})
	}
}

func (x *Client) CallStrict(ctx context.Context, req tl.Dynamic) (tl.Dynamic, error) {
	_, send := x.BindSchema()
	return send(ctx, req)
}

func (x *Managed) CallStrict(ctx context.Context, req tl.Dynamic) (tl.Dynamic, error) {
	_, send := x.BindSchema()
	return send(ctx, req)
}

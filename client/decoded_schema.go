package client

import (
	"context"
	"github.com/i-execute/GTG/tl"
)

// CallWithDecodeSchema returns the immutable source schema used to decode this
// response, even if a refresh or a pushed handler changes the active layer
// before the caller resumes. Ordinary Call policy and retry behavior apply.
func (x *Client) CallWithDecodeSchema(ctx context.Context, req tl.Dynamic) (tl.Dynamic, *tl.Schema, error) {
	var s *tl.Schema
	v, e := x.callAtSchemaRecorded(ctx, nil, req, &s)
	return v, s, e
}
func (x *Managed) CallWithDecodeSchema(ctx context.Context, req tl.Dynamic) (tl.Dynamic, *tl.Schema, error) {
	type reply struct {
		v tl.Dynamic
		s *tl.Schema
	}
	result, e := managedCall(x, ctx, func(ctx context.Context, session RPCSession) (reply, error) {
		if c, ok := session.(interface {
			CallWithDecodeSchema(context.Context, tl.Dynamic) (tl.Dynamic, *tl.Schema, error)
		}); ok {
			v, s, e := c.CallWithDecodeSchema(ctx, req)
			return reply{v, s}, e
		}
		v, e := session.Call(ctx, req)
		return reply{v: v}, e
	})
	return result.v, result.s, e
}

// NextUpdateWithSchema returns the decoding layer with a pushed result. A
// custom managed session that supplies only NextUpdate has no known provenance.
func (x *Client) NextUpdateWithSchema(ctx context.Context) (*ObjectResult, *tl.Schema, error) {
	var s *tl.Schema
	v, e := x.nextUpdateRecorded(ctx, &s)
	if e != nil {
		return nil, nil, e
	}
	return v, s, nil
}
func (x *Managed) NextUpdateWithSchema(ctx context.Context) (*ObjectResult, *tl.Schema, error) {
	var s *tl.Schema
	v, e := x.nextUpdateRecorded(ctx, &s)
	if e != nil {
		return nil, nil, e
	}
	return v, s, nil
}

type updateSourceWithSchema interface {
	NextUpdateWithSchema(context.Context) (*ObjectResult, *tl.Schema, error)
}

func sourcedDynamicUpdate(ctx context.Context, x updateSourceWithSchema) (tl.Dynamic, *tl.Schema, error) {
	result, s, e := x.NextUpdateWithSchema(ctx)
	if e != nil {
		return tl.Dynamic{}, nil, e
	}
	v, e := projectedDynamicUpdate(result)
	return v, s, e
}
func (x *Client) NextDynamicUpdateWithSchema(ctx context.Context) (tl.Dynamic, *tl.Schema, error) {
	return sourcedDynamicUpdate(ctx, x)
}
func (x *Managed) NextDynamicUpdateWithSchema(ctx context.Context) (tl.Dynamic, *tl.Schema, error) {
	return sourcedDynamicUpdate(ctx, x)
}

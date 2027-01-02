package updates

import (
	"context"
	"github.com/i-execute/GTG/tl"
)

type schemaOrigin struct {
	schema   *tl.Schema
	supplied bool
}
type originKey struct{}

// DecodingSchema reports the layer supplied for this particular delivery.
// Native clients record the exact decoder snapshot. For a legacy custom RPC
// caller exposing only ActiveSchema, the pointer is sampled around its call;
// such a caller must implement CallWithDecodeSchema to prove provenance across
// arbitrary swaps. A supplied nil means the layer cannot be identified.
func DecodingSchema(ctx context.Context) (schema *tl.Schema, supplied bool) {
	if ctx == nil {
		return nil, false
	}
	o, _ := ctx.Value(originKey{}).(schemaOrigin)
	return o.schema, o.supplied
}
func (o schemaOrigin) context(ctx context.Context) context.Context {
	if !o.supplied && ctx.Value(originKey{}) == nil {
		return ctx
	}
	return context.WithValue(ctx, originKey{}, o)
}

type decodedFetcher func(context.Context, Snapshot) (Difference, schemaOrigin, error)

func fetchWithOrigin(ctx context.Context, c Caller, r tl.Dynamic) (tl.Dynamic, schemaOrigin, error) {
	if source, ok := c.(interface {
		CallWithDecodeSchema(context.Context, tl.Dynamic) (tl.Dynamic, *tl.Schema, error)
	}); ok {
		v, s, e := source.CallWithDecodeSchema(ctx, r)
		return v, schemaOrigin{s, true}, e
	}
	if source, ok := c.(interface{ ActiveSchema() *tl.Schema }); ok {
		before := source.ActiveSchema()
		v, e := c.Call(ctx, r)
		if before != source.ActiveSchema() {
			before = nil
		}
		return v, schemaOrigin{before, true}, e
	}
	v, e := c.Call(ctx, r)
	return v, schemaOrigin{}, e
}

// ApplyWithSchema scopes this push to the layer that decoded it. Recovery
// pages have their own source and do not inherit an interrupted push's layer.
func (x *Engine) ApplyWithSchema(ctx context.Context, value tl.Dynamic, source *tl.Schema) error {
	if ctx == nil {
		return ErrState
	}
	return x.Apply((schemaOrigin{source, true}).context(ctx), value)
}

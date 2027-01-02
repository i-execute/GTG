package client

import (
	"context"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

type UnrecognizedUpdateError struct{ Result *ObjectResult }

func (e *UnrecognizedUpdateError) Error() string {
	return "gtg: pushed update is not recognized by the active schema"
}
func (e *UnrecognizedUpdateError) Unwrap() error {
	if e != nil && e.Result.DecodeError() != nil {
		return e.Result.DecodeError()
	}
	return tlpack.ErrUnknownConstructor
}

type updateSource interface {
	NextUpdate(context.Context) (*ObjectResult, error)
}

func dynamicUpdate(ctx context.Context, source updateSource) (tl.Dynamic, error) {
	v, err := source.NextUpdate(ctx)
	if err != nil {
		return tl.Dynamic{}, err
	}
	return projectedDynamicUpdate(v)
}

func projectedDynamicUpdate(v *ObjectResult) (tl.Dynamic, error) {
	if v == nil || v.Object() == nil {
		return tl.Dynamic{}, &UnrecognizedUpdateError{Result: v}
	}
	return v.Dynamic(), nil
}
func (x *Client) UpdateStreamEnabled() bool { return x.supportsConcurrent() }
func (x *Client) NextDynamicUpdate(ctx context.Context) (tl.Dynamic, error) {
	return dynamicUpdate(ctx, x)
}
func (x *Managed) UpdateStreamEnabled() bool {
	if x == nil {
		return false
	}
	if err := x.mu.RLockContext(context.Background()); err != nil {
		return false
	}
	defer x.mu.RUnlock()
	return x.config.UpdateBuffer > 0
}
func (x *Managed) NextDynamicUpdate(ctx context.Context) (tl.Dynamic, error) {
	return dynamicUpdate(ctx, x)
}

package client

import (
	"context"
	"errors"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

var ErrUpdatesDisabled = errors.New("gtg: continuous updates not enabled")
var ErrUpdatesOverflow = bootstrap.ErrStreamOverflow

// NextUpdate waits for a pushed Telegram object without invoking any RPC.
// Only one consumer should drain a connection's updates. Results own their
// backing wire buffer; the handler may retain them and may call RPC methods
// on this client concurrently. Unknown constructors remain available through
// ObjectResult.Unknown or ObjectResult.Raw/DecodeError for nested unknowns.
func (x *Client) NextUpdate(ctx context.Context) (*ObjectResult, error) {
	return x.nextUpdateRecorded(ctx, nil)
}

func (x *Client) nextUpdateRecorded(ctx context.Context, decoded **tl.Schema) (*ObjectResult, error) {
	if x == nil || x.cdnOnly || x.mediaOnly {
		return nil, ErrUpdatesDisabled
	}
	ctx, finish, err := x.operationContext(ctx)
	if err != nil {
		return nil, err
	}
	defer finish()
	if err := x.mu.RLockContext(ctx); err != nil {
		return nil, err
	}
	stream := x.stream
	x.mu.RUnlock()
	if stream == nil {
		return nil, ErrUpdatesDisabled
	}
	body, err := stream.Next(ctx)
	if err != nil {
		return nil, err
	}
	snap := x.ActiveSnapshot()
	if decoded != nil {
		*decoded = snap.Schema
	}
	// DecodeWith borrows bytes. Retain the queue-owned buffer until the object
	// becomes unreachable; do not clear it after decoding.
	object, unknown, err := tlpack.DecodeWith(snap.Registry, body, tlpack.DefaultLimits())
	if err != nil {
		if errors.Is(err, tlpack.ErrUnknownConstructor) {
			// TL nested values are not length-framed. Preserve the entire event
			// for decoding after a schema refresh instead of guessing its length.
			return &ObjectResult{raw: body, decodeErr: err}, nil
		}
		clear(body)
		return nil, err
	}
	raw := body
	if unknown != nil {
		clear(body)
		raw = unknown.Raw
	}
	return &ObjectResult{object: object, unknown: unknown, raw: raw}, nil
}

func (x *Client) RunUpdates(ctx context.Context, handle func(context.Context, *ObjectResult) error) error {
	if handle == nil {
		return ErrParam
	}
	for {
		update, err := x.NextUpdate(ctx)
		if err != nil {
			return err
		}
		if err = handle(ctx, update); err != nil {
			return err
		}
	}
}

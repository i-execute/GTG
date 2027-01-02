package client

import "context"

// operationContext couples an RPC to both caller cancellation and client Close.
// lifetime/shutdown are initialized before Dial publishes the client and never
// replaced, so Close can interrupt a locked RPC without waiting for its mutex.
func (x *Client) operationContext(ctx context.Context) (context.Context, func(), error) {
	return operationContext(ctx, x.lifetime)
}

func operationContext(ctx, lifetime context.Context) (context.Context, func(), error) {
	if ctx == nil {
		return nil, nil, ErrRPC
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if lifetime == nil {
		return ctx, func() {}, nil
	}
	if err := lifetime.Err(); err != nil {
		return nil, nil, err
	}
	operation, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(lifetime, cancel)
	return operation, func() { stop(); cancel() }, nil
}

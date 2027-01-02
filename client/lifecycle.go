package client

import (
	"context"
	"errors"
	"time"
)

// LifecycleOptions controls the long-running connection supervisor in
// Managed.RunLifecycle (keepalive pings, bounded exponential reconnect backoff,
// optional push polling, and lifecycle hooks).
type LifecycleOptions struct {
	PingInterval   time.Duration
	PushInterval   time.Duration
	InitialBackoff time.Duration
	MaxBackoff     time.Duration
	OnConnect      func()
	OnDisconnect   func(error)
}

func (o LifecycleOptions) normalized() LifecycleOptions {
	if o.PingInterval <= 0 {
		o.PingInterval = 25 * time.Second
	}
	if o.InitialBackoff <= 0 {
		o.InitialBackoff = 250 * time.Millisecond
	}
	if o.MaxBackoff <= 0 {
		o.MaxBackoff = 15 * time.Second
	}
	if o.MaxBackoff < o.InitialBackoff {
		o.MaxBackoff = o.InitialBackoff
	}
	return o
}

// RunLifecycle maintains the Managed connection until ctx is cancelled or the
// client is closed. It connects eagerly, sends periodic keepalive pings,
// optionally drains server-pushed frames, and automatically reconnects with
// capped exponential backoff after transport drops.
func (x *Managed) RunLifecycle(ctx context.Context, opts LifecycleOptions) error {
	if x == nil || ctx == nil {
		return ErrLifecycle
	}
	ctx, finish, err := operationContext(ctx, x.lifetime)
	if err != nil {
		return err
	}
	defer finish()
	opts = opts.normalized()
	backoff := opts.InitialBackoff

	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := x.Connect(ctx); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if opts.OnDisconnect != nil {
				opts.OnDisconnect(err)
			}
			var transport *TransportError
			if errors.As(err, &transport) {
				return err
			}
			if waitContext(ctx, backoff) != nil {
				return ctx.Err()
			}
			backoff = nextBackoff(backoff, opts.MaxBackoff)
			continue
		}
		if opts.OnConnect != nil {
			opts.OnConnect()
		}

		healthy, err := x.superviseSession(ctx, opts)
		if healthy {
			backoff = opts.InitialBackoff
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if opts.OnDisconnect != nil {
			opts.OnDisconnect(err)
		}
		var transport *TransportError
		if errors.As(err, &transport) {
			return err
		}
		if waitContext(ctx, backoff) != nil {
			return ctx.Err()
		}
		backoff = nextBackoff(backoff, opts.MaxBackoff)
	}
}

func (x *Managed) superviseSession(ctx context.Context, opts LifecycleOptions) (bool, error) {
	var healthy bool
	pingTicker := time.NewTicker(opts.PingInterval)
	defer pingTicker.Stop()

	var pushC <-chan time.Time
	var pushTicker *time.Ticker
	if opts.PushInterval > 0 {
		pushTicker = time.NewTicker(opts.PushInterval)
		defer pushTicker.Stop()
		pushC = pushTicker.C
	}

	for {
		select {
		case <-ctx.Done():
			return healthy, ctx.Err()
		case <-pingTicker.C:
			if err := x.Ping(ctx, uint64(time.Now().UnixNano())); err != nil {
				return healthy, err
			}
			healthy = true
		case <-pushC:
			pollCtx, cancel := context.WithTimeout(ctx, opts.PushInterval)
			err := x.PollPush(pollCtx)
			cancel()
			if err != nil {
				return healthy, err
			}
		}
	}
}

func nextBackoff(current, max time.Duration) time.Duration {
	next := current * 2
	if next > max || next <= 0 {
		return max
	}
	return next
}

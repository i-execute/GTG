package tgdial

import (
	"context"
	"sync"

	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/turbo"
)

type bridgeSession struct {
	client *client.Client
	key    []byte
	salt   [8]byte
	offset int64
}
type bridgeSlot struct {
	abandoned bool
	ready     chan struct{}
	value     *bridgeSession
	err       error
}
type bridgePool struct {
	mu     sync.Mutex
	slots  map[int32]*bridgeSlot
	closed bool
}

func (d *Dialer) operation(ctx context.Context) (context.Context, func(), error) {
	if ctx == nil || d == nil || d.life == nil {
		return nil, nil, turbo.ErrLanes
	}
	if e := ctx.Err(); e != nil {
		return nil, nil, e
	}
	if e := d.life.Err(); e != nil {
		return nil, nil, e
	}
	op, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(d.life, cancel)
	return op, func() { stop(); cancel() }, nil
}
func (d *Dialer) bridgeFor(ctx context.Context, home int32, open func(context.Context, int32) (*bridgeSession, error)) (*bridgeSession, error) {
	p := &d.bridges
	var s *bridgeSlot
	for {
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		p.mu.Lock()
		if p.closed {
			p.mu.Unlock()
			return nil, context.Canceled
		}
		if s := p.slots[home]; s != nil {
			p.mu.Unlock()
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-s.ready:
				if e := ctx.Err(); e != nil {
					return nil, e
				}
				if s.abandoned {
					continue
				}
				return s.value, s.err
			}
		}
		if p.slots == nil {
			p.slots = make(map[int32]*bridgeSlot)
		}
		s = &bridgeSlot{ready: make(chan struct{})}
		p.slots[home] = s
		p.mu.Unlock()
		break
	}
	v, err := open(ctx, home)
	p.mu.Lock()
	if p.closed {
		err = context.Canceled
	} else if e := ctx.Err(); e != nil {
		err = e
		s.abandoned = true
	}
	if err == nil && v == nil {
		err = turbo.ErrLanes
	}
	var discard *bridgeSession
	if err != nil {
		delete(p.slots, home)
		discard, v = v, nil
	}
	s.value, s.err = v, err
	close(s.ready)
	p.mu.Unlock()
	if discard != nil {
		_ = discard.client.Close()
	}
	return v, err
}
func (d *Dialer) Close() error {
	if d == nil || d.stop == nil {
		return nil
	}
	d.stop()
	p := &d.bridges
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	var sessions []*client.Client
	for _, s := range p.slots {
		if s.value != nil {
			sessions = append(sessions, s.value.client)
		}
	}
	p.slots = nil
	p.mu.Unlock()
	var first error
	for _, c := range sessions {
		if err := c.Close(); err != nil && first == nil {
			first = err
		}
	}
	return first
}

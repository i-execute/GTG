package runtime

import (
	"context"
	"errors"
)

var ErrDialogueBusy = errors.New("gtg runtime: nested dialogue mutation is busy")

type fsmScope struct{ fsm *FSM }
type dialogueLane struct {
	hold chan struct{}
	refs int
}

func (x *FSM) acquire(ctx context.Context, key DialogueKey) (func(), error) {
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	x.mu.Lock()
	if x.lanes == nil {
		x.lanes = make(map[DialogueKey]*dialogueLane)
	}
	l := x.lanes[key]
	if l == nil {
		l = &dialogueLane{hold: make(chan struct{}, 1)}
		x.lanes[key] = l
	}
	l.refs++
	x.mu.Unlock()
	var err error
	if nested, _ := ctx.Value(fsmScope{x}).(bool); nested {
		select {
		case l.hold <- struct{}{}:
		default:
			err = ErrDialogueBusy
		}
	} else {
		select {
		case l.hold <- struct{}{}:
		case <-ctx.Done():
			err = ctx.Err()
		}
	}
	unref := func() {
		x.mu.Lock()
		l.refs--
		if l.refs == 0 {
			delete(x.lanes, key)
		}
		x.mu.Unlock()
	}
	if err != nil {
		unref()
		return nil, err
	}
	release := func() { <-l.hold; unref() }
	if err = ctx.Err(); err != nil {
		release()
		return nil, err
	}
	return release, nil
}

func (x *FSM) acquireStore(ctx context.Context) error {
	if x.storeGate == nil {
		return ErrFSM
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case x.storeGate <- struct{}{}:
		if e := ctx.Err(); e != nil {
			x.releaseStore()
			return e
		}
		return nil
	}
}

func (x *FSM) releaseStore() { <-x.storeGate }

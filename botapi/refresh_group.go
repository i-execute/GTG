package botapi

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"
)

type catalogFlight struct {
	done      chan struct{}
	err       error
	abandoned bool
}
type catalogRefreshGroup struct {
	lock        sync.Mutex
	active      map[*http.Client]*catalogFlight
	lastDefault time.Time
}

func (g *catalogRefreshGroup) run(ctx context.Context, client *http.Client, run func(context.Context, *http.Client) error) error {
	if ctx == nil || run == nil {
		return ErrConfig
	}
	if client == nil {
		client = http.DefaultClient
	}
	defaultWindow := client == http.DefaultClient && client.Transport == nil && client.Jar == nil && client.CheckRedirect == nil && client.Timeout == 0
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		g.lock.Lock()
		if defaultWindow && !g.lastDefault.IsZero() && time.Since(g.lastDefault) < 5*time.Second {
			g.lock.Unlock()
			return nil
		}
		if flight := g.active[client]; flight != nil {
			g.lock.Unlock()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-flight.done:
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if flight.abandoned {
				continue
			}
			return flight.err
		}
		if g.active == nil {
			g.active = make(map[*http.Client]*catalogFlight)
		}
		f := &catalogFlight{done: make(chan struct{})}
		g.active[client] = f
		g.lock.Unlock()
		limited, cancel := context.WithTimeout(ctx, 45*time.Second)
		err := run(limited, client)
		cancel()
		if errors.Is(err, ErrCatalogSuperseded) {
			err = nil
		}
		g.lock.Lock()
		f.err, f.abandoned = err, err != nil && ctx.Err() != nil
		if err == nil && defaultWindow {
			g.lastDefault = time.Now()
		}
		delete(g.active, client)
		close(f.done)
		g.lock.Unlock()
		return err
	}
}

var scheduledCatalog catalogRefreshGroup

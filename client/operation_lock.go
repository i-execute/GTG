package client

import (
	"context"
	"sync"

	"golang.org/x/sync/semaphore"
)

const concurrentOperations int64 = 128

// operationMutex protects one coherent schema/session snapshot while permitting
// concurrent stream RPCs. Unlike sync.RWMutex, queued acquisitions honor the
// caller's context, including while initialization or schema adoption is pending.
type operationMutex struct {
	once sync.Once
	gate *semaphore.Weighted
}

func (m *operationMutex) init() {
	m.once.Do(func() { m.gate = semaphore.NewWeighted(concurrentOperations) })
}
func (m *operationMutex) acquire(ctx context.Context, n int64) error {
	m.init()
	return m.gate.Acquire(ctx, n)
}
func (m *operationMutex) TryLock() bool {
	m.init()
	return m.gate.TryAcquire(concurrentOperations)
}
func (m *operationMutex) Lock()   { _ = m.acquire(context.Background(), concurrentOperations) }
func (m *operationMutex) Unlock() { m.gate.Release(concurrentOperations) }
func (m *operationMutex) LockContext(ctx context.Context) error {
	return m.acquire(ctx, concurrentOperations)
}
func (m *operationMutex) RLockContext(ctx context.Context) error { return m.acquire(ctx, 1) }
func (m *operationMutex) RUnlock()                               { m.gate.Release(1) }

// lockSession returns with a stable session/schema snapshot held. Sync sockets
// stay exclusive; continuous streams permit up to 128 concurrent RPCs. Init,
// auth changes, close, and schema adoption stay exclusive.
func (x *Client) lockSession(ctx context.Context, initialize bool) (func(), error) {
	if initialize && (x.cdnOnly || x.mediaOnly) {
		return nil, ErrParam
	}
	for {
		if err := x.mu.RLockContext(ctx); err != nil {
			return nil, err
		}
		if x.session == nil {
			x.mu.RUnlock()
			return nil, ErrRPC
		}
		if x.stream != nil && (!initialize || x.initialized) {
			return x.mu.RUnlock, nil
		}
		x.mu.RUnlock()
		if err := x.mu.LockContext(ctx); err != nil {
			return nil, err
		}
		if x.session == nil {
			x.mu.Unlock()
			return nil, ErrRPC
		}
		release := x.mu.Unlock
		if initialize && !x.initialized {
			pushed, err := x.initialize(ctx)
			if len(pushed) != 0 {
				release = func() {
					x.mu.Unlock()
					x.dispatchPushedObjects(ctx, pushed)
				}
			}
			if err != nil {
				release()
				return nil, err
			}
		}
		if x.stream == nil {
			return release, nil
		}
		release()
	}
}

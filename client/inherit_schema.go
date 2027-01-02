package client

import "context"

func (x *Client) InheritSchema(ctx context.Context, source *Client) error {
	if ctx == nil || source == nil || x == nil {
		return ErrRPC
	}
	if e := ctx.Err(); e != nil {
		return e
	}
	selected := source.currentSnapshot()
	if x == source || selected == x.currentSnapshot() {
		return nil
	}
	if e := x.mu.LockContext(ctx); e != nil {
		return e
	}
	defer x.mu.Unlock()
	if e := ctx.Err(); e != nil {
		return e
	}
	current := x.currentSnapshot()
	if current.Schema == selected.Schema && current.Registry == selected.Registry && current.Layer == selected.Layer && current.revision == selected.revision {
		return nil
	}
	x.publishLocked(selected.Schema, selected.Registry, selected.Layer, selected.revision)
	return nil
}

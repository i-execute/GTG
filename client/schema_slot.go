package client

import (
	"context"
	"sync"
	"time"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

// SchemaSnapshot is a single immutable tuple of Schema, compiled Registry,
// layer number, and monotonic epoch. Reading it via one atomic load guarantees
// all four fields are mutually consistent without holding any mutex.
type SchemaSnapshot struct {
	Schema   *tl.Schema
	Registry *tlpack.Registry
	Layer    int
	Epoch    uint64
}

type trackedRevision struct {
	commit            string
	observed          time.Time
	api, wire, header string
}

func revisionOf(a *schema.Accepted) trackedRevision {
	if !a.Meta.FetchedAt.IsZero() {
		if lock, e := a.Meta.TDLibLock(); e == nil {
			return trackedRevision{commit: lock.Commit, observed: a.Meta.FetchedAt, api: lock.Files["telegram_api.tl"].SHA256, wire: lock.Files["mtproto_api.tl"].SHA256, header: lock.Files["Version.h"].SHA256}
		}
	}
	return trackedRevision{}
}

type publishedSchema struct {
	SchemaSnapshot
	revision trackedRevision
}

var (
	builtinSnapshotOnce sync.Once
	builtinSnapshotVal  *publishedSchema
)

func builtinSnapshot() *publishedSchema {
	builtinSnapshotOnce.Do(func() {
		builtinSnapshotVal = &publishedSchema{SchemaSnapshot: SchemaSnapshot{
			Schema:   schema.Builtin(),
			Registry: schema.BuiltinRegistry(),
			Layer:    schema.BuiltinLayer(),
			Epoch:    0,
		}}
	})
	return builtinSnapshotVal
}

// ActiveSnapshot returns the client's current immutable schema snapshot in a
// single atomic load. Callers never observe mismatched schema/registry/layer.
func (x *Client) ActiveSnapshot() *SchemaSnapshot {
	tuple := x.currentSnapshot().SchemaSnapshot
	return &tuple
}

func (x *Client) currentSnapshot() *publishedSchema {
	if x != nil {
		if snap := x.snapshot.Load(); snap != nil {
			return snap
		}
	}
	return builtinSnapshot()
}

func (x *Client) schemaNow() *tl.Schema {
	return x.currentSnapshot().Schema
}

func (x *Client) registryNow() *tlpack.Registry {
	return x.currentSnapshot().Registry
}

func (x *Client) ActiveSchema() *tl.Schema {
	return x.currentSnapshot().Schema
}

func (x *Client) ActiveRegistry() *tlpack.Registry {
	return x.currentSnapshot().Registry
}

func (x *Client) ActiveLayer() int {
	snap := x.currentSnapshot()
	if snap.Layer <= 0 {
		return schema.BuiltinLayer()
	}
	return snap.Layer
}

// SetSchema compiles value before acquiring the exclusive operation gate, then
// atomically publishes a new SchemaSnapshot with an incremented Epoch and
// forces the next RPC to re-send invokeWithLayer.
func (x *Client) SetSchema(value *tl.Schema, layer int) error {
	if x == nil || value == nil || layer <= 0 {
		return ErrRPC
	}
	reg, err := tlpack.Compile(value.Declarations())
	if err != nil {
		return err
	}
	return x.publishSnapshot(context.Background(), value, reg, layer, trackedRevision{})
}

func (x *Client) publishSnapshot(ctx context.Context, value *tl.Schema, reg *tlpack.Registry, layer int, revision trackedRevision) error {
	if x == nil || value == nil || reg == nil || layer <= 0 {
		return ErrRPC
	}
	if e := x.mu.LockContext(ctx); e != nil {
		return e
	}
	defer x.mu.Unlock()
	if e := ctx.Err(); e != nil {
		return e
	}
	x.publishLocked(value, reg, layer, revision)
	return nil
}

func (s *publishedSchema) advanceOnly(reg *tlpack.Registry, layer int, revision trackedRevision) *publishedSchema {
	if s.Registry != reg || s.Layer != layer || s.revision.commit == "" || revision.commit == "" || !revision.observed.After(s.revision.observed) {
		return nil
	}
	return &publishedSchema{SchemaSnapshot: s.SchemaSnapshot, revision: revision}
}

func (x *Client) publishLocked(value *tl.Schema, reg *tlpack.Registry, layer int, revision trackedRevision) {
	var nextEpoch uint64 = 1
	if prev := x.snapshot.Load(); prev != nil {
		if advanced := prev.advanceOnly(reg, layer, revision); advanced != nil {
			x.snapshot.Store(advanced)
			return
		}
		nextEpoch = prev.Epoch + 1
	}
	x.snapshot.Store(&publishedSchema{revision: revision, SchemaSnapshot: SchemaSnapshot{
		Schema:   value,
		Registry: reg,
		Layer:    layer,
		Epoch:    nextEpoch,
	}})
	x.initialized = false
}

func (r trackedRevision) sameContent(other trackedRevision) bool {
	return r.commit != "" && r.commit == other.commit && r.api == other.api && r.wire == other.wire && r.header == other.header
}

func (s *publishedSchema) reuse(a *schema.Accepted, r trackedRevision) *schema.Accepted {
	if a.Layer == s.Layer && a.Registry != s.Registry && s.revision.sameContent(r) {
		result := *a
		result.Schema, result.Registry = s.Schema, s.Registry
		return &result
	}
	return a
}

func (s *publishedSchema) kept(a *schema.Accepted, why string) *schema.Accepted {
	return &schema.Accepted{Schema: s.Schema, Registry: s.Registry, Layer: s.Layer,
		Report: schema.Report{Layer: s.Layer, Source: "active", Warnings: append(append([]string(nil), a.Report.Warnings...), why)}}
}

// A fallback must never displace a custom schema, even at the same layer.
// A validated desktop schema can extend the builtin layer on initial load.
func (s *publishedSchema) keep(a *schema.Accepted, allowLower bool, candidate trackedRevision) *schema.Accepted {
	if s.revision.commit != "" && s.revision.commit == candidate.commit && (a.Layer != s.Layer || !s.revision.sameContent(candidate)) {
		return s.kept(a, "kept active schema: inconsistent immutable source")
	}

	if a.Layer > s.Layer || (allowLower && a.Layer < s.Layer) {
		return nil
	}
	if a.Layer == s.Layer {
		if s.revision.commit != "" && candidate.commit != "" {
			if s.revision.commit == candidate.commit {
				if candidate.observed.After(s.revision.observed) {
					return nil
				}
				return s.reuse(a, candidate)
			}
			if candidate.observed.After(s.revision.observed) {
				return nil
			}
			return s.kept(a, "kept active schema: older source observation")
		}
		if a.Registry == s.Registry {
			return a
		}
		if s.Epoch == 0 && s.Schema == schema.Builtin() && a.Schema != schema.Builtin() {
			return nil
		}
	}
	return s.kept(a, "kept active schema")
}

// ApplySchemaUpdate accepts a compiled revision from schema.Loader.
func (x *Client) ApplySchemaUpdate(update schema.Update) (*schema.Accepted, error) {
	a, allow := update.Candidate()
	return x.applyResolved(update.Context(), a, allow)
}

func (x *Client) applyResolved(ctx context.Context, a *schema.Accepted, allowLower bool) (*schema.Accepted, error) {
	if x == nil || a == nil || a.Schema == nil || a.Registry == nil || a.Layer <= 0 {
		return nil, ErrRPC
	}
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	revision := revisionOf(a)
	if kept := x.currentSnapshot().keep(a, allowLower, revision); kept != nil {
		return kept, nil
	}
	if e := x.mu.LockContext(ctx); e != nil {
		return nil, e
	}
	defer x.mu.Unlock()
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	if kept := x.currentSnapshot().keep(a, allowLower, revision); kept != nil {
		return kept, nil
	}
	a = x.currentSnapshot().reuse(a, revision)
	x.publishLocked(a.Schema, a.Registry, a.Layer, revision)
	return a, nil
}

// SyncSchema resolves and installs a newer schema. AllowLower permits rollback.
func (x *Client) SyncSchema(ctx context.Context, opts schema.ResolveOptions) (*schema.Accepted, error) {
	if x == nil || ctx == nil {
		return nil, ErrRPC
	}
	a, err := schema.Resolve(ctx, opts)
	if err != nil {
		return nil, err
	}
	return x.applyResolved(ctx, a, opts.AllowLower || opts.Validate.AllowLower)
}

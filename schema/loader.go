package schema

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync/atomic"

	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

type Target interface{ SetSchema(*tl.Schema, int) error }

// Update carries a validated schema and its matching registry. Only the
// resolver and loader construct updates. SetSchema remains the explicit
// replacement API for callers supplying their own schema.
type Update struct {
	ctx        context.Context
	candidate  *Accepted
	allowLower bool
}

// Context is the originating Apply lifetime. Receivers must not retain it after
// publishing, and must honor it when waiting to publish a candidate.
func (u Update) Context() context.Context {
	if u.ctx == nil {
		return context.Background()
	}
	return u.ctx
}

// Candidate returns the resolved schema and whether a downgrade was requested.
func (u Update) Candidate() (*Accepted, bool) { return u.candidate, u.allowLower }

// Compiled targets compare against their active snapshot under the same lock
// that publishes a replacement. Legacy targets still receive SetSchema.
type compiledTarget interface {
	ApplySchemaUpdate(Update) (*Accepted, error)
}

type LoaderOptions struct {
	Mode       Mode
	Store      *DesktopStore
	Validation ValidateOptions
}

// Loader fetches and validates schemas at explicit startup/refresh boundaries.
// Track falls back to validated cache or the last accepted/builtin schema.
// Offline never makes HTTP requests, including the TDLib cross-check.
type Loader struct {
	gate       chan struct{}
	mode       Mode
	store      *DesktopStore
	validation ValidateOptions
	current    atomic.Pointer[Accepted]
}

func NewLoader(options LoaderOptions) (*Loader, error) {
	if options.Mode == "" {
		options.Mode = ModeTrack
	}
	mode, err := ParseMode(string(options.Mode))
	if err != nil {
		return nil, err
	}
	if mode != ModePinned && options.Store == nil {
		return nil, fmt.Errorf("%w: schema store required", ErrValidate)
	}
	validation := options.Validation
	validation.BuiltinLayer = BuiltinLayer()
	validation.BuiltinDecls = Builtin().Len()
	x := &Loader{gate: make(chan struct{}, 1), mode: mode, store: options.Store, validation: validation}
	x.current.Store(builtinAccepted())
	return x, nil
}

func (x *Loader) Current() *Accepted {
	if x == nil {
		return nil
	}
	return copyAccepted(x.current.Load())
}

// Apply publishes only a validated, compilable schema accepted by target.
// Fallbacks and cache-write failures are returned in Report.Warnings. A target
// rejection returns an error without changing the loader or on-disk cache.
func (x *Loader) Apply(ctx context.Context, target Target) (*Accepted, error) {
	if x == nil || x.gate == nil || ctx == nil || target == nil {
		return nil, ErrValidate
	}
	select {
	case x.gate <- struct{}{}:
		defer func() { <-x.gate }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var accepted, validated *Accepted
	var fetched *DesktopBundle
	if x.mode != ModePinned {
		var candidate *Accepted
		var err error
		if x.mode == ModeTrack {
			bundle, fetchErr := x.store.FetchCandidate(ctx)
			err = fetchErr
			if err == nil {
				candidate, err = x.validate(ctx, bundle, false)
				if err == nil {
					fetched = &bundle
					validated = copyAccepted(candidate)
				}
			}
		}
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		if x.mode == ModeOffline || err != nil {
			freshErr := err
			bundle, loadErr := x.store.LoadContext(ctx)
			err = loadErr
			if err == nil {
				candidate, err = x.validate(ctx, bundle, true)
				if err == nil {
					validated = copyAccepted(candidate)
				}
			}
			if freshErr != nil {
				if candidate != nil {
					candidate.Report.Warnings = append(candidate.Report.Warnings, "using cached schema: "+freshErr.Error())
				} else if err != nil {
					err = fmt.Errorf("upstream: %w; cache: %w", freshErr, err)
				}
			}
		}
		if err == nil && candidate != nil {
			accepted = candidate
		} else if err != nil {
			accepted = copyAccepted(x.current.Load())
			accepted.Report.Warnings = append(accepted.Report.Warnings, "keeping last accepted schema: "+err.Error())
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if accepted == nil {
		accepted = copyAccepted(x.current.Load())
	}
	accepted, ours, publishErr := x.publish(ctx, target, accepted)
	if publishErr != nil || !ours {
		return accepted, publishErr
	}
	if fetched != nil {
		if err := x.store.restore(ctx, *fetched, true, x.validation.AllowLower); err != nil {
			if errors.Is(err, ErrStaleCache) {
				winner, loadErr := x.store.LoadContext(ctx)
				if loadErr != nil {
					return nil, fmt.Errorf("%w: cannot read winning revision: %w", err, loadErr)
				}
				replacement, loadErr := x.validate(ctx, winner, true)
				if loadErr != nil {
					return nil, fmt.Errorf("%w: cannot validate winning revision: %w", err, loadErr)
				}
				validated = copyAccepted(replacement)
				replacement.Report.Warnings = append(replacement.Report.Warnings, "using newer cached schema: "+err.Error())
				accepted, ours, publishErr = x.publish(ctx, target, replacement)
				if publishErr != nil || !ours {
					return accepted, publishErr
				}
			} else {
				accepted.Report.Warnings = append(accepted.Report.Warnings, "accepted schema could not be cached: "+err.Error())
			}
		}
	}
	// Do not accumulate transient warnings or replace state on fallback.
	if validated != nil {
		validated.Registry = accepted.Registry
		x.current.Store(validated)
	}
	return accepted, nil
}

func (x *Loader) publish(ctx context.Context, target Target, accepted *Accepted) (*Accepted, bool, error) {
	if e := ctx.Err(); e != nil {
		return nil, false, e
	}
	if t, ok := target.(compiledTarget); ok {
		active, err := t.ApplySchemaUpdate(Update{ctx: ctx, candidate: accepted, allowLower: x.validation.AllowLower})
		if err != nil {
			return nil, false, err
		}
		if active != accepted {
			// A matching revision can keep the target's already compiled registry.
			// Keep our locally validated schema/metadata, never a private fallback.
			if active == nil || active.Registry == nil || active.Layer != accepted.Layer || active.Meta.Source != tdlibSource || accepted.Meta.Source != tdlibSource || active.Meta.Commit != accepted.Meta.Commit || !active.Meta.FetchedAt.Equal(accepted.Meta.FetchedAt) || !sameSourceRevision(active.Meta, accepted.Meta) {
				return active, false, nil
			}
			if _, err := tlpack.RegistryForSchema(accepted.Schema, active.Registry); err != nil {
				return nil, false, fmt.Errorf("%w: target returned different wire layout: %v", ErrValidate, err)
			}
			accepted.Registry = active.Registry
		}
	} else if err := target.SetSchema(accepted.Schema, accepted.Layer); err != nil {
		return nil, false, err
	}
	return accepted, true, nil
}

func (x *Loader) validate(ctx context.Context, bundle DesktopBundle, cached bool) (*Accepted, error) {
	if bundle.Meta.Layer <= 0 || bundle.Meta.Layer > math.MaxInt32 {
		return nil, ErrValidate
	}
	opts := x.validation
	if x.mode == ModeOffline || cached {
		opts.SkipTDLib = true
	}
	active := x.current.Load()
	if supersededRevision(active.Meta, bundle.Meta, opts.AllowLower) {
		return nil, revisionConflict(active.Meta, bundle.Meta)
	}
	if !cached && bundle.Meta.Source == tdlibSource {
		if old, e := x.store.readMeta(); e == nil && supersededRevision(old, bundle.Meta, opts.AllowLower) {
			if verified, e := x.store.LoadContext(ctx); e == nil && supersededRevision(verified.Meta, bundle.Meta, opts.AllowLower) {
				return nil, revisionConflict(verified.Meta, bundle.Meta)
			}
			if e := ctx.Err(); e != nil {
				return nil, e
			}
		}
	}
	if active.Meta.Source == tdlibSource && bundle.Meta.Source == tdlibSource &&
		active.Meta.Commit == bundle.Meta.Commit && sameSourceRevision(active.Meta, bundle.Meta) &&
		active.Meta.Files["api.tl"].SHA256 == bundle.Meta.Files["api.tl"].SHA256 {
		if err := verifyTDLibBody(bundle); err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if active.Meta.FetchedAt.After(bundle.Meta.FetchedAt) {
			bundle.Meta.FetchedAt = active.Meta.FetchedAt
		}
		report := active.Report
		report.Warnings = append([]string(nil), report.Warnings...)
		return &Accepted{Schema: active.Schema, Registry: active.Registry, Layer: active.Layer, Report: report, Meta: bundle.Meta}, nil
	}
	report, parsed, err := Validate(ctx, bundle, opts)
	if err != nil {
		return nil, err
	}
	if bundle.Meta.Layer < active.Layer && !opts.AllowLower {
		return nil, fmt.Errorf("%w: refusing layer downgrade", ErrValidate)
	}
	// FetchCandidate computes both digests and Load verifies them. Keep the
	// compiled registry when only transport metadata (ETag, time) changed.
	if active.Layer == bundle.Meta.Layer && active.Meta.Source == bundle.Meta.Source && active.Meta.Files != nil &&
		active.Meta.Files["api.tl"].SHA256 == bundle.Meta.Files["api.tl"].SHA256 &&
		active.Meta.Files["mtproto.tl"].SHA256 == bundle.Meta.Files["mtproto.tl"].SHA256 {
		return &Accepted{Schema: active.Schema, Registry: active.Registry, Layer: active.Layer, Report: report, Meta: bundle.Meta}, nil
	}
	merged, err := assembleTrackedSchema(parsed, bundle)
	if err != nil {
		return nil, err
	}
	reg, err := compileTrackedSchema(merged, bundle.Meta.Source)
	if err != nil {
		return nil, err
	}
	return &Accepted{Schema: merged, Registry: reg, Layer: bundle.Meta.Layer, Report: report, Meta: bundle.Meta}, nil
}

func copyAccepted(value *Accepted) *Accepted {
	if value == nil {
		return nil
	}
	result := *value
	result.Report.Warnings = append([]string(nil), value.Report.Warnings...)
	if value.Meta.Files != nil {
		result.Meta.Files = make(map[string]DesktopFileMeta, len(value.Meta.Files))
		for key, item := range value.Meta.Files {
			result.Meta.Files[key] = item
		}
	}
	return &result
}

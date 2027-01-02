package schema

import (
	"context"
	"errors"
	"fmt"
	"math"
)

// ResolveOptions configures automatic schema resolution (pinned, offline cache,
// or live tracking against TDLib by default with validation and fallback).
type ResolveOptions struct {
	Mode       Mode
	CacheDir   string
	Store      *DesktopStore
	Validate   ValidateOptions
	AllowLower bool
	Fallback   bool
}

// Resolve fetches or loads the active schema according to Mode, validates it,
// merges MTProto wire declarations from Builtin(), compiles a tlpack.Registry,
// and returns the Accepted bundle. In ModeTrack, candidates are validated and
// compiled BEFORE persisting to cache so invalid upstream updates never corrupt
// a good on-disk cache. In ModeOffline, no HTTP requests are made (including
// TDLib cross-checks). When Fallback is true and network/cache loading fails,
// it falls back cleanly to a validated cache (if available) or Builtin().
func Resolve(ctx context.Context, opts ResolveOptions) (*Accepted, error) {
	return resolve(ctx, opts, false)
}

// TrackAndPersist accepts only a verified tracking candidate successfully written
// to the cache. Pass ModeTrack and disable fallback when using this entry point.
func TrackAndPersist(ctx context.Context, opts ResolveOptions) (*Accepted, error) {
	return resolve(ctx, opts, true)
}

func resolve(ctx context.Context, opts ResolveOptions, mustPersist bool) (*Accepted, error) {
	if ctx == nil {
		return nil, ErrValidate
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	mode, err := ParseMode(string(opts.Mode))
	if err != nil {
		return nil, err
	}
	if mustPersist && (mode != ModeTrack || opts.Fallback) {
		return nil, fmt.Errorf("%w: persistence requires tracking without fallback", ErrValidate)
	}
	fallback := func(reasons ...string) *Accepted {
		a := builtinAccepted()
		a.Report.Warnings = append(a.Report.Warnings, reasons...)
		return a
	}
	if mode == ModePinned {
		return builtinAccepted(), nil
	}
	store := opts.Store
	if store == nil {
		if opts.CacheDir == "" {
			err := fmt.Errorf("%w: cache dir required for mode %s", ErrValidate, mode)
			if opts.Fallback {
				return fallback("using builtin schema: " + err.Error()), nil
			}
			return nil, err
		}
		var err error
		store, err = NewTDLib(TDLibOptions{Dir: opts.CacheDir})
		if err != nil {
			if opts.Fallback {
				return fallback("using builtin schema: " + err.Error()), nil
			}
			return nil, err
		}
	}

	validateAndCompile := func(bundle DesktopBundle, cached bool) (*Accepted, error) {
		if bundle.Meta.Layer <= 0 || bundle.Meta.Layer > math.MaxInt32 {
			return nil, fmt.Errorf("%w: invalid layer %d", ErrValidate, bundle.Meta.Layer)
		}
		vopts := opts.Validate
		if vopts.BuiltinLayer <= 0 {
			vopts.BuiltinLayer = BuiltinLayer()
		}
		if vopts.BuiltinDecls <= 0 {
			vopts.BuiltinDecls = Builtin().Len()
		}
		if opts.AllowLower {
			vopts.AllowLower = true
		}
		if mode == ModeOffline || cached {
			vopts.SkipTDLib = true
		}
		report, parsed, err := Validate(ctx, bundle, vopts)
		if err != nil {
			return nil, err
		}
		merged, err := assembleTrackedSchema(parsed, bundle)
		if err != nil {
			return nil, err
		}
		reg, err := compileTrackedSchema(merged, bundle.Meta.Source)
		if err != nil {
			return nil, fmt.Errorf("%w: compile registry: %v", ErrValidate, err)
		}
		return &Accepted{
			Schema:   merged,
			Registry: reg,
			Layer:    bundle.Meta.Layer,
			Report:   report,
			Meta:     bundle.Meta,
		}, nil
	}

	var freshErr error
track:
	for mode == ModeTrack {
		bundle, err := store.FetchCandidate(ctx)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		if err == nil {
			accepted, valErr := validateAndCompile(bundle, false)
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			if valErr == nil {
				if persistErr := store.restore(ctx, bundle, true, opts.AllowLower || opts.Validate.AllowLower); persistErr != nil {
					if e := ctx.Err(); e != nil {
						return nil, e
					}
					if errors.Is(persistErr, ErrStaleCache) && opts.Fallback {
						freshErr = persistErr
						break track
					}
					if mustPersist || errors.Is(persistErr, ErrStaleCache) {
						return nil, fmt.Errorf("%w: cache verified schema: %w", ErrDesktop, persistErr)
					}
					accepted.Report.Warnings = append(accepted.Report.Warnings, "accepted schema could not be cached: "+persistErr.Error())
				}
				return accepted, nil
			}
			freshErr = valErr
		} else {
			freshErr = err
		}
		if !opts.Fallback {
			return nil, freshErr
		}
		break
	}

	cachedBundle, loadErr := store.LoadContext(ctx)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if loadErr == nil {
		accepted, valErr := validateAndCompile(cachedBundle, true)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		if valErr == nil {
			if freshErr != nil {
				accepted.Report.Warnings = append(accepted.Report.Warnings, "using cached schema: "+freshErr.Error())
			}
			return accepted, nil
		}
		loadErr = valErr
	}
	if opts.Fallback {
		reasons := []string{}
		if freshErr != nil {
			reasons = append(reasons, "using builtin schema; upstream: "+freshErr.Error())
		}
		if loadErr != nil {
			reasons = append(reasons, "using builtin schema; cache: "+loadErr.Error())
		}
		return fallback(reasons...), nil
	}
	if freshErr != nil {
		return nil, freshErr
	}
	return nil, loadErr
}

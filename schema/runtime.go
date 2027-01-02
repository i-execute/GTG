package schema

import (
	"fmt"
	"math"
	"sync"
	"sync/atomic"

	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

type Accepted struct {
	Schema   *tl.Schema
	Registry *tlpack.Registry
	Layer    int
	Report   Report
	Meta     DesktopMeta
}

type Runtime struct {
	mode       Mode
	allowLower bool
	builtin    *Accepted
	current    atomic.Pointer[Accepted]
	mu         sync.Mutex
	adoptErr   error
}

func NewRuntime(mode Mode, builtin *tl.Schema, builtinLayer int, allowLower bool) *Runtime {
	var reg *tlpack.Registry
	if builtin != nil {
		reg, _ = tlpack.RegistryForSchema(builtin, nil)
	}
	value := &Runtime{mode: mode, allowLower: allowLower, builtin: &Accepted{Schema: builtin, Registry: reg, Layer: builtinLayer}}
	value.current.Store(value.builtin)
	return value
}

func NewBuiltinRuntime(mode Mode, allowLower bool) *Runtime {
	value := &Runtime{
		mode:       mode,
		allowLower: allowLower,
		builtin:    builtinAccepted(),
	}
	value.current.Store(value.builtin)
	return value
}

func (x *Runtime) Registry() *tlpack.Registry {
	if x == nil {
		return nil
	}
	cur := x.current.Load()
	if cur == nil {
		return nil
	}
	return cur.Registry
}

func (x *Runtime) Mode() Mode {
	if x == nil {
		return ModePinned
	}
	return x.mode
}

func (x *Runtime) Builtin() *Accepted {
	if x == nil {
		return nil
	}
	return copyAccepted(x.builtin)
}

func (x *Runtime) Current() *Accepted {
	if x == nil {
		return nil
	}
	return copyAccepted(x.current.Load())
}

func (x *Runtime) LastError() error {
	if x == nil {
		return nil
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.adoptErr
}

func (x *Runtime) Adopt(candidate *Accepted) error {
	if x == nil {
		return ErrValidate
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if candidate == nil || candidate.Schema == nil {
		x.adoptErr = fmt.Errorf("%w: empty candidate", ErrValidate)
		return x.adoptErr
	}
	if candidate.Layer <= 0 || candidate.Layer > math.MaxInt32 || candidate.Meta.Layer != 0 && candidate.Meta.Layer != candidate.Layer || candidate.Report.Layer != 0 && candidate.Report.Layer != candidate.Layer {
		x.adoptErr = fmt.Errorf("%w: inconsistent layer: candidate=%d metadata=%d report=%d", ErrValidate, candidate.Layer, candidate.Meta.Layer, candidate.Report.Layer)
		return x.adoptErr
	}
	active := x.current.Load()
	if active != nil && active.Schema != nil && candidate.Layer < active.Layer && !x.allowLower {
		x.adoptErr = fmt.Errorf("%w: refusing layer %d below active layer %d", ErrValidate, candidate.Layer, active.Layer)
		return x.adoptErr
	}
	next := copyAccepted(candidate)
	known := active != nil && next.Schema == active.Schema && next.Meta.Source == active.Meta.Source && (next.Registry == nil || next.Registry == active.Registry)
	if known && active.Registry != nil {
		next.Registry = active.Registry
	} else {
		reg, err := verifyTrackedRegistry(next.Schema, next.Registry, next.Meta.Source)
		if err != nil {
			x.adoptErr = fmt.Errorf("%w: inconsistent registry: %w", ErrValidate, err)
			return x.adoptErr
		}
		next.Registry = reg
	}
	x.adoptErr = nil
	if active != nil && active.Schema != nil && next.Layer < active.Layer {
		x.adoptErr = fmt.Errorf("%w: active layer lowered from %d to %d by explicit flag", ErrValidate, active.Layer, next.Layer)
	}
	x.current.Store(next)
	return nil
}

func (x *Runtime) AdoptValidated(candidate *Accepted, report Report, meta DesktopMeta) error {
	if candidate == nil {
		return x.Adopt(nil)
	}
	next := *candidate
	next.Report = report
	next.Meta = meta
	return x.Adopt(&next)
}

func (x *Runtime) ResetToBuiltin() {
	if x == nil {
		return
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	x.current.Store(x.builtin)
	x.adoptErr = nil
}

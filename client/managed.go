package client

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/views"
)

var ErrLifecycle = errors.New("gtg: client lifecycle failed")
var ErrSchemaBusy = errors.New("gtg: managed schema refresh requires an idle client")
var ErrObjectSession = errors.New("gtg: session does not support object RPC")

type RPCSession interface {
	Call(context.Context, tl.Dynamic) (tl.Dynamic, error)
	Ping(uint64) error
	Close() error
}

type ObjectSession interface {
	RPCSession
	CallObject(context.Context, *tlpack.Object) (*ObjectResult, error)
}

type schemaSetter interface{ SetSchema(*tl.Schema, int) error }

type SessionDialer func(context.Context, Config) (RPCSession, error)
type DCResolver func(context.Context, Config, int) (Config, error)

type RetryPolicy struct {
	MaxAttempts  int
	Backoff      time.Duration
	MaxFloodWait time.Duration
}

type managedConn struct {
	gen        uint64
	session    RPCSession
	concurrent bool
}

type Managed struct {
	mu             operationMutex
	lifetime       context.Context
	shutdown       context.CancelFunc
	config         Config
	dial           SessionDialer
	resolve        DCResolver
	policy         RetryPolicy
	session        RPCSession
	gen            uint64
	live           atomic.Pointer[managedConn]
	snapshot       atomic.Pointer[SchemaSnapshot]
	explicitSchema atomic.Bool
	onUpdate       atomic.Pointer[func(*tlpack.Object)]
	closed         atomic.Bool
}

func hasDialTarget(config Config) bool {
	if config.WS != nil {
		return config.WS.DC != 0
	}
	if config.Proxy != nil {
		return config.DC != 0 && config.Proxy.Address != ""
	}
	return config.Endpoint != ""
}

func NewManaged(config Config, dialer SessionDialer, resolver DCResolver, policy RetryPolicy) (*Managed, error) {
	if !hasDialTarget(config) || len(config.AuthKey) != 256 || dialer == nil {
		return nil, ErrLifecycle
	}
	if policy.MaxAttempts < 1 {
		policy.MaxAttempts = 1
	}
	if policy.Backoff < 0 || policy.MaxFloodWait < 0 {
		return nil, ErrLifecycle
	}
	x := &Managed{
		config:  cloneConfig(config),
		dial:    dialer,
		resolve: resolver,
		policy:  policy,
	}
	x.lifetime, x.shutdown = context.WithCancel(context.Background())
	x.snapshot.Store(builtinSnapshot())
	startSchemaRefresh(x.lifetime, config, x)
	return x, nil
}

func DialManaged(config Config, resolver DCResolver, policy RetryPolicy) (*Managed, error) {
	return NewManaged(config, func(ctx context.Context, config Config) (RPCSession, error) {
		config.skipSchemaRefresh = true
		return Dial(ctx, config)
	}, resolver, policy)
}

// ActiveSnapshot returns the managed client's immutable SchemaSnapshot via a
// single atomic load without waiting for any network operation.
func (x *Managed) ActiveSnapshot() *SchemaSnapshot {
	if x != nil {
		if snap := x.snapshot.Load(); snap != nil {
			return snap
		}
	}
	return builtinSnapshot()
}

func (x *Managed) ActiveSchema() *tl.Schema {
	return x.ActiveSnapshot().Schema
}

func (x *Managed) ActiveRegistry() *tlpack.Registry {
	return x.ActiveSnapshot().Registry
}

func (x *Managed) ActiveLayer() int {
	return x.ActiveSnapshot().Layer
}

func (x *Managed) Config() Config {
	if x == nil {
		return Config{}
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	return cloneConfig(x.config)
}

// BuildObject constructs a method or nested constructor from the managed
// client's accepted schema snapshot without blocking on active RPCs.
func (x *Managed) BuildObject(name string, fields map[string]tlpack.Value) (*tlpack.Object, error) {
	if x == nil || name == "" {
		return nil, ErrLifecycle
	}
	if x.closed.Load() || (x.lifetime != nil && x.lifetime.Err() != nil) {
		return nil, ErrLifecycle
	}
	return buildObject(x.ActiveSnapshot().Registry, name, fields)
}

// BuildAny constructs a method or nested constructor from native Go / JSON
// values using the accepted schema snapshot without blocking on active RPCs.
func (x *Managed) BuildAny(name string, params Params) (*tlpack.Object, error) {
	if x == nil || name == "" {
		return nil, ErrLifecycle
	}
	if x.closed.Load() || (x.lifetime != nil && x.lifetime.Err() != nil) {
		return nil, ErrLifecycle
	}
	return buildAnyObject(x.ActiveSnapshot().Registry, name, params)
}

// Connect eagerly resolves the schema (if Config.Schema is set), opens the
// underlying MTProto connection, and verifies it is ready.
func (x *Managed) Connect(ctx context.Context) error {
	if x == nil || ctx == nil {
		return ErrLifecycle
	}
	ctx, finish, err := operationContext(ctx, x.lifetime)
	if err != nil {
		return err
	}
	defer finish()
	if err := x.mu.LockContext(ctx); err != nil {
		return err
	}
	defer x.mu.Unlock()
	if x.closed.Load() {
		return ErrLifecycle
	}
	if x.config.Schema != nil && !x.explicitSchema.Load() {
		accepted, err := schema.Resolve(ctx, *x.config.Schema)
		if err != nil {
			return err
		}
		if accepted.Schema == nil || accepted.Registry == nil || accepted.Layer <= 0 {
			return ErrLifecycle
		}
		if err := x.applySnapshotLocked(accepted.Schema, accepted.Registry, accepted.Layer); err != nil {
			return err
		}
		x.explicitSchema.Store(true)
	}
	_, err = x.ensureLocked(ctx)
	return err
}

// SyncSchema resolves and atomically hot-swaps a SchemaSnapshot onto this
// Managed client and its active connection. Returns ErrSchemaBusy if any RPC or
// connection replacement is active. Never updates Managed state if the active
// session rejects SetSchema.
func (x *Managed) SyncSchema(ctx context.Context, opts schema.ResolveOptions) (*schema.Accepted, error) {
	if x == nil || ctx == nil {
		return nil, ErrLifecycle
	}
	accepted, err := schema.Resolve(ctx, opts)
	if err != nil {
		return nil, err
	}
	if accepted.Schema == nil || accepted.Registry == nil || accepted.Layer <= 0 {
		return nil, ErrLifecycle
	}
	if !x.mu.TryLock() {
		return nil, ErrSchemaBusy
	}
	defer x.mu.Unlock()
	if x.closed.Load() {
		return nil, ErrLifecycle
	}
	if err := x.applySnapshotLocked(accepted.Schema, accepted.Registry, accepted.Layer); err != nil {
		return nil, err
	}
	x.explicitSchema.Store(true)
	return accepted, nil
}

// SetSchema compiles value before touching the client, requires an idle client
// (returning ErrSchemaBusy otherwise), applies the schema to the active session
// first, and only publishes the new SchemaSnapshot when the session accepts it.
func (x *Managed) SetSchema(value *tl.Schema, layer int) error {
	if x == nil || value == nil || layer <= 0 {
		return ErrLifecycle
	}
	reg, err := tlpack.Compile(value.Declarations())
	if err != nil {
		return err
	}
	if !x.mu.TryLock() {
		return ErrSchemaBusy
	}
	defer x.mu.Unlock()
	if x.closed.Load() {
		return ErrLifecycle
	}
	if err := x.applySnapshotLocked(value, reg, layer); err != nil {
		return err
	}
	x.explicitSchema.Store(true)
	return nil
}

func (x *Managed) applySnapshotLocked(value *tl.Schema, reg *tlpack.Registry, layer int) error {
	if x.session != nil {
		setter, ok := x.session.(schemaSetter)
		if !ok {
			return ErrLifecycle
		}
		if err := setter.SetSchema(value, layer); err != nil {
			return err
		}
	}
	var nextEpoch uint64 = 1
	if prev := x.snapshot.Load(); prev != nil {
		nextEpoch = prev.Epoch + 1
	}
	x.snapshot.Store(&SchemaSnapshot{
		Schema:   value,
		Registry: reg,
		Layer:    layer,
		Epoch:    nextEpoch,
	})
	return nil
}

func (x *Managed) OnUpdate(fn func(*tlpack.Object)) {
	if x == nil {
		return
	}
	if fn == nil {
		x.onUpdate.Store(nil)
	} else {
		x.onUpdate.Store(&fn)
	}
	if mc := x.live.Load(); mc != nil {
		if c, ok := mc.session.(*Client); ok {
			c.OnUpdate(fn)
		}
	}
}

func sessionSupportsConcurrency(s RPCSession) bool {
	if c, ok := s.(*Client); ok {
		return c.supportsConcurrent()
	}
	return false
}

// acquireOp acquires either a shared slot (when the live session supports
// concurrent multiplexed RPCs) or an exclusive slot (when dialing or using a
// synchronous transport). Connection replacement is always serialized by
// generation so concurrent callers never trample a freshly restored generation.
func (x *Managed) acquireOp(ctx context.Context) (*managedConn, func(), error) {
	for {
		if err := x.mu.RLockContext(ctx); err != nil {
			return nil, nil, err
		}
		if x.closed.Load() {
			x.mu.RUnlock()
			return nil, nil, ErrLifecycle
		}
		if mc := x.live.Load(); mc != nil && mc.concurrent {
			return mc, x.mu.RUnlock, nil
		}
		x.mu.RUnlock()

		if err := x.mu.LockContext(ctx); err != nil {
			return nil, nil, err
		}
		if x.closed.Load() {
			x.mu.Unlock()
			return nil, nil, ErrLifecycle
		}
		mc, err := x.ensureLocked(ctx)
		if err != nil {
			x.mu.Unlock()
			return nil, nil, err
		}
		if !mc.concurrent {
			return mc, x.mu.Unlock, nil
		}
		// Release exclusive lock and re-acquire a shared RLock slot so
		// concurrent RPCs can execute in parallel on this stream generation.
		x.mu.Unlock()
	}
}

func managedCall[T any](x *Managed, ctx context.Context, invoke func(context.Context, RPCSession) (T, error)) (T, error) {
	var zero T
	if x == nil || ctx == nil {
		return zero, ErrLifecycle
	}
	ctx, finish, err := operationContext(ctx, x.lifetime)
	if err != nil {
		return zero, err
	}
	defer finish()
	var last error
	for attempt := 0; attempt < x.policy.MaxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return zero, err
		}
		mc, release, err := x.acquireOp(ctx)
		var callErr error
		var value T
		if err == nil {
			value, callErr = invoke(ctx, mc.session)
			release()
			if callErr == nil {
				return value, nil
			}
			err = callErr
		}
		last = err
		if errors.Is(err, ErrParam) || errors.Is(err, ErrObjectSession) {
			return zero, err
		}
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			if ctx.Err() != nil {
				return zero, err
			}
		}
		var transport *TransportError
		if errors.As(err, &transport) {
			// Transport flooding has no retry duration; invalid keys/packets
			// require explicit owner recovery. Never auto-reconnect-loop.
			return zero, err
		}
		var gen uint64
		if mc != nil {
			gen = mc.gen
		}
		action, handleErr := x.handleCallError(ctx, gen, err, attempt)
		if handleErr != nil {
			return zero, handleErr
		}
		if action == retryStop {
			return zero, err
		}
	}
	if last == nil {
		last = ErrLifecycle
	}
	return zero, last
}

func (x *Managed) Call(ctx context.Context, request tl.Dynamic) (tl.Dynamic, error) {
	return managedCall(x, ctx, func(ctx context.Context, session RPCSession) (tl.Dynamic, error) {
		return session.Call(ctx, request)
	})
}

// CallObject executes a compiled tlpack.Object with Managed retry, FLOOD_WAIT,
// DC migration, and generation-safe reconnect handling.
func (x *Managed) CallObject(ctx context.Context, req *tlpack.Object) (*ObjectResult, error) {
	if x == nil || req == nil || req.Plan() == nil {
		return nil, ErrLifecycle
	}
	return managedCall(x, ctx, func(ctx context.Context, session RPCSession) (*ObjectResult, error) {
		if osess, ok := session.(ObjectSession); ok {
			return osess.CallObject(ctx, req)
		}
		dyn, err := session.Call(ctx, tlpack.ObjectToDynamic(req))
		if err != nil {
			return nil, err
		}
		reg := x.ActiveRegistry()
		obj, convErr := tlpack.DynamicToObject(reg, dyn)
		if convErr != nil {
			return nil, convErr
		}
		return &ObjectResult{object: obj}, nil
	})
}

func (x *Managed) InvokeObject(ctx context.Context, name string, fields map[string]tlpack.Value) (*ObjectResult, error) {
	if x == nil {
		return nil, ErrLifecycle
	}
	if name == "" {
		return nil, ErrParam
	}
	return managedCall(x, ctx, func(ctx context.Context, session RPCSession) (*ObjectResult, error) {
		if caller, ok := session.(interface {
			InvokeObject(context.Context, string, map[string]tlpack.Value) (*ObjectResult, error)
		}); ok {
			return caller.InvokeObject(ctx, name, fields)
		}
		if osess, ok := session.(ObjectSession); ok {
			obj, err := buildObject(x.ActiveRegistry(), name, fields)
			if err != nil {
				return nil, err
			}
			return osess.CallObject(ctx, obj)
		}
		return nil, ErrObjectSession
	})
}

func (x *Managed) InvokeAny(ctx context.Context, name string, params Params) (*ObjectResult, error) {
	if x == nil {
		return nil, ErrLifecycle
	}
	if name == "" {
		return nil, ErrParam
	}
	return managedCall(x, ctx, func(ctx context.Context, session RPCSession) (*ObjectResult, error) {
		if caller, ok := session.(interface {
			InvokeAny(context.Context, string, Params) (*ObjectResult, error)
		}); ok {
			return caller.InvokeAny(ctx, name, params)
		}
		obj, err := buildAnyObject(x.ActiveRegistry(), name, params)
		if err != nil {
			return nil, err
		}
		if osess, ok := session.(ObjectSession); ok {
			return osess.CallObject(ctx, obj)
		}
		return nil, ErrObjectSession
	})
}

func (x *Managed) AuthorizeBot(ctx context.Context, token []byte) (*ObjectResult, error) {
	if x == nil || len(token) == 0 {
		return nil, ErrLifecycle
	}
	cfg := x.Config()
	defer clear(cfg.AuthKey)
	defer clear(cfg.APIHash)
	if cfg.APIID <= 0 || len(cfg.APIHash) == 0 {
		return nil, ErrLifecycle
	}
	reg := x.ActiveRegistry()
	req, err := views.AuthImportBotAuthorization(reg, int32(cfg.APIID), string(cfg.APIHash), string(token))
	if err != nil {
		return nil, err
	}
	return x.CallObject(ctx, req)
}

func (x *Managed) GetMeUser(ctx context.Context) (views.User, error) {
	reg := x.ActiveRegistry()
	self, err := views.InputUserSelf(reg)
	if err != nil {
		return views.User{}, err
	}
	req, err := views.UsersGetUsers(reg, self)
	if err != nil {
		return views.User{}, err
	}
	res, err := x.CallObject(ctx, req)
	if err != nil {
		return views.User{}, err
	}
	list := res.List()
	if len(list) == 0 {
		return views.User{}, ErrRPC
	}
	obj, ok := list[0].Object()
	if !ok {
		return views.User{}, ErrRPC
	}
	user, ok := views.UserOf(obj)
	if !ok {
		return views.User{}, ErrRPC
	}
	return user, nil
}

func (x *Managed) GetConfig(ctx context.Context) (views.Config, error) {
	reg := x.ActiveRegistry()
	req, err := views.HelpGetConfig(reg)
	if err != nil {
		return views.Config{}, err
	}
	res, err := x.CallObject(ctx, req)
	if err != nil {
		return views.Config{}, err
	}
	cfg, ok := views.ConfigOf(res.Object())
	if !ok {
		return views.Config{}, ErrRPC
	}
	return cfg, nil
}

func (x *Managed) ExportAuthorization(ctx context.Context, targetDC int) (views.ExportedAuthorization, error) {
	if targetDC <= 0 {
		return views.ExportedAuthorization{}, ErrParam
	}
	reg := x.ActiveRegistry()
	req, err := views.AuthExportAuthorization(reg, int32(targetDC))
	if err != nil {
		return views.ExportedAuthorization{}, err
	}
	res, err := x.CallObject(ctx, req)
	if err != nil {
		return views.ExportedAuthorization{}, err
	}
	exp, ok := views.ExportedAuthorizationOf(res.Object())
	if !ok {
		return views.ExportedAuthorization{}, ErrRPC
	}
	return exp, nil
}

// NextUpdate waits for an unsolicited update without holding the managed RPC
// gate so handlers can invoke RPCs concurrently on the same connection.
func (x *Managed) NextUpdate(ctx context.Context) (*ObjectResult, error) {
	if x == nil || ctx == nil {
		return nil, ErrLifecycle
	}
	ctx, finish, err := operationContext(ctx, x.lifetime)
	if err != nil {
		return nil, err
	}
	defer finish()
	mc, release, err := x.acquireOp(ctx)
	if err != nil {
		return nil, err
	}
	session := mc.session
	release()
	receiver, ok := session.(interface {
		NextUpdate(context.Context) (*ObjectResult, error)
	})
	if !ok {
		return nil, ErrUpdatesDisabled
	}
	return receiver.NextUpdate(ctx)
}

func (x *Managed) RunUpdates(ctx context.Context, handle func(context.Context, *ObjectResult) error) error {
	if handle == nil {
		return ErrParam
	}
	for {
		update, err := x.NextUpdate(ctx)
		if err != nil {
			return err
		}
		if err = handle(ctx, update); err != nil {
			return err
		}
	}
}

func (x *Managed) Ping(ctx context.Context, id uint64) error {
	if x == nil || ctx == nil {
		return ErrLifecycle
	}
	ctx, finish, err := operationContext(ctx, x.lifetime)
	if err != nil {
		return err
	}
	defer finish()
	mc, release, err := x.acquireOp(ctx)
	if err != nil {
		return err
	}
	var pingErr error
	if contextual, ok := mc.session.(interface {
		PingContext(context.Context, uint64) error
	}); ok {
		pingErr = contextual.PingContext(ctx, id)
	} else {
		pingErr = mc.session.Ping(id)
	}
	release()
	if pingErr != nil {
		var transport *TransportError
		if !errors.As(pingErr, &transport) {
			x.dropGeneration(mc.gen)
		}
		return pingErr
	}
	return nil
}

func (x *Managed) PollPush(ctx context.Context) error {
	if x == nil || ctx == nil {
		return ErrLifecycle
	}
	ctx, finish, err := operationContext(ctx, x.lifetime)
	if err != nil {
		return err
	}
	defer finish()
	mc, release, err := x.acquireOp(ctx)
	if err != nil {
		return err
	}
	session := mc.session
	release()
	if c, ok := session.(*Client); ok {
		if err := c.PollPush(ctx); err != nil {
			if errors.Is(err, ErrUpdatesDisabled) {
				return nil
			}
			x.dropGeneration(mc.gen)
			return err
		}
	}
	return nil
}

func (x *Managed) Disconnect() error {
	if x == nil {
		return ErrLifecycle
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.closed.Load() {
		return ErrLifecycle
	}
	x.dropLocked()
	return nil
}

func (x *Managed) SessionState() (salt [8]byte, offset int64, ok bool) {
	if x == nil {
		return [8]byte{}, 0, false
	}
	if err := x.mu.RLockContext(context.Background()); err != nil {
		return [8]byte{}, 0, false
	}
	defer x.mu.RUnlock()
	if x.closed.Load() {
		return [8]byte{}, 0, false
	}
	mc := x.live.Load()
	if mc == nil || mc.session == nil {
		return [8]byte{}, 0, false
	}
	state, has := mc.session.(interface {
		SessionState() ([8]byte, int64, bool)
	})
	if !has {
		return [8]byte{}, 0, false
	}
	return state.SessionState()
}

func (x *Managed) DiagSnapshot() []FrameDiag {
	if x == nil {
		return nil
	}
	if err := x.mu.RLockContext(context.Background()); err != nil {
		return nil
	}
	mc := x.live.Load()
	x.mu.RUnlock()
	if mc == nil {
		return nil
	}
	if c, ok := mc.session.(*Client); ok {
		return c.DiagSnapshot()
	}
	return nil
}

func (x *Managed) KeepAlive(ctx context.Context, interval time.Duration) error {
	if x == nil || ctx == nil || interval < 100*time.Millisecond {
		return ErrLifecycle
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := x.Ping(ctx, uint64(time.Now().UnixNano())); err != nil {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(100 * time.Millisecond):
					return err
				}
			}
		}
	}
}

func (x *Managed) Close() error {
	if x == nil {
		return nil
	}
	if x.shutdown != nil {
		x.shutdown()
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.closed.Load() {
		return nil
	}
	x.closed.Store(true)
	err := x.closeSessionLocked()
	clear(x.config.AuthKey)
	clear(x.config.APIHash)
	return err
}

type retryAction uint8

const (
	retryContinue retryAction = iota
	retryStop
)

func (x *Managed) handleCallError(ctx context.Context, gen uint64, err error, attempt int) (retryAction, error) {
	var rpc *RPCError
	if errors.As(err, &rpc) {
		if rpc.MigrateDC > 0 && x.resolve != nil {
			if migErr := x.migrateGeneration(ctx, gen, rpc.MigrateDC); migErr != nil {
				return retryStop, migErr
			}
			return retryContinue, nil
		}
		if rpc.FloodWait > 0 {
			wait := time.Duration(rpc.FloodWait) * time.Second
			if x.policy.MaxFloodWait == 0 || wait > x.policy.MaxFloodWait {
				return retryStop, err
			}
			if waitContext(ctx, wait) != nil {
				return retryStop, ctx.Err()
			}
			return retryContinue, nil
		}
		return retryStop, err
	}
	if gen != 0 {
		x.dropGeneration(gen)
	}
	if attempt+1 < x.policy.MaxAttempts && x.policy.Backoff != 0 {
		if waitContext(ctx, x.policy.Backoff) != nil {
			return retryStop, ctx.Err()
		}
	}
	return retryContinue, nil
}

func (x *Managed) ensureLocked(ctx context.Context) (*managedConn, error) {
	if mc := x.live.Load(); mc != nil {
		return mc, nil
	}
	config := cloneConfig(x.config)
	if x.explicitSchema.Load() {
		config.Schema = nil
		config.SchemaLoader = nil
	}
	defer clear(config.AuthKey)
	defer clear(config.APIHash)
	session, err := x.dial(ctx, config)
	if err != nil {
		return nil, err
	}
	if x.explicitSchema.Load() {
		snap := x.ActiveSnapshot()
		setter, ok := session.(schemaSetter)
		if !ok {
			_ = session.Close()
			return nil, ErrLifecycle
		}
		if err := setter.SetSchema(snap.Schema, snap.Layer); err != nil {
			_ = session.Close()
			return nil, err
		}
	} else if c, ok := session.(*Client); ok {
		x.snapshot.Store(c.ActiveSnapshot())
	}
	if c, ok := session.(*Client); ok {
		if cb := x.onUpdate.Load(); cb != nil && *cb != nil {
			c.OnUpdate(*cb)
		}
	}
	x.session = session
	x.gen++
	mc := &managedConn{
		gen:        x.gen,
		session:    session,
		concurrent: sessionSupportsConcurrency(session),
	}
	x.live.Store(mc)
	return mc, nil
}

func (x *Managed) migrateGeneration(ctx context.Context, gen uint64, dc int) error {
	if err := x.mu.LockContext(ctx); err != nil {
		return err
	}
	defer x.mu.Unlock()
	if x.closed.Load() {
		return ErrLifecycle
	}
	// Another concurrent caller already migrated past this generation.
	if gen != 0 && x.gen != gen {
		return nil
	}
	current := cloneConfig(x.config)
	next, err := x.resolve(ctx, current, dc)
	if err != nil {
		clear(current.AuthKey)
		clear(current.APIHash)
		return err
	}
	if !hasDialTarget(next) || len(next.AuthKey) != 256 {
		clear(current.AuthKey)
		clear(current.APIHash)
		return ErrLifecycle
	}
	replacement := cloneConfig(next)
	clear(current.AuthKey)
	clear(current.APIHash)
	x.dropLocked()
	clear(x.config.AuthKey)
	clear(x.config.APIHash)
	x.config = replacement
	return nil
}

func (x *Managed) dropGeneration(gen uint64) {
	x.mu.Lock()
	defer x.mu.Unlock()
	if gen != 0 && x.gen != gen {
		return
	}
	x.dropLocked()
}

func (x *Managed) dropLocked() {
	_ = x.closeSessionLocked()
}

func (x *Managed) closeSessionLocked() error {
	x.live.Store(nil)
	if x.session == nil {
		return nil
	}
	err := x.session.Close()
	x.session = nil
	return err
}

func waitContext(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func cloneConfig(value Config) Config {
	result := value
	result.AuthKey = append([]byte(nil), value.AuthKey...)
	result.APIHash = append([]byte(nil), value.APIHash...)
	if value.Proxy != nil {
		p := *value.Proxy
		p.Secret = append([]byte(nil), value.Proxy.Secret...)
		result.Proxy = &p
	}
	if value.WS != nil {
		w := *value.WS
		result.WS = &w
	}
	if value.Schema != nil {
		s := *value.Schema
		result.Schema = &s
	}
	return result
}

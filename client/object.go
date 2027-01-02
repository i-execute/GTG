package client

import (
	"context"
	"fmt"
	"sync"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

// Each in-flight request has exclusive scratch until Exchange returns.
type requestBuffer []byte

var requestBuffers = sync.Pool{New: func() any { return new(requestBuffer) }}

func (b *requestBuffer) encode(reg *tlpack.Registry, obj *tlpack.Object) ([]byte, error) {
	clear(*b) // A schema retry may encode a shorter request.
	wire, err := reg.EncodeTo((*b)[:0], obj)
	if err == nil {
		*b = wire
	}
	return wire, err
}

func (b *requestBuffer) release() {
	clear(*b)
	// Keep ordinary file parts reusable. Larger one-off RPCs bypass the pool.
	if cap(*b) <= 1<<20 {
		*b = (*b)[:0]
		requestBuffers.Put(b)
	}
}

type scalarResult struct {
	value tlpack.Value
	name  string
}

type ObjectResult struct {
	scalar    *scalarResult
	kind      tlpack.Kind
	object    *tlpack.Object
	list      []tlpack.Value
	unknown   *tlpack.Unknown
	raw       []byte
	decodeErr error
}

// Value exposes any schema result, including unboxed scalars and vectors.
// Scalar int64 values retain all 64 bits. Buffers belong to this result.
func (r *ObjectResult) Value() tlpack.Value {
	if r == nil {
		return tlpack.Value{}
	}
	if r.scalar != nil {
		return r.scalar.value
	}
	if r.object != nil {
		return tlpack.VObject(r.object)
	}
	if r.kind == tlpack.KindList || r.list != nil {
		return tlpack.VList(r.list)
	}
	if r.unknown != nil {
		return tlpack.VUnknown(*r.unknown)
	}
	return tlpack.Value{}
}

// Raw is populated for pushed updates, including schema-unknown nested values.
// The caller owns its lifetime; treat captured Telegram payloads as private data.
func (r *ObjectResult) Raw() []byte {
	if r == nil {
		return nil
	}
	return r.raw
}

func (r *ObjectResult) DecodeError() error {
	if r == nil {
		return nil
	}
	return r.decodeErr
}

func (r *ObjectResult) Object() *tlpack.Object {
	if r == nil {
		return nil
	}
	return r.object
}

func (r *ObjectResult) List() []tlpack.Value {
	if r == nil {
		return nil
	}
	return r.list
}

func (r *ObjectResult) Unknown() *tlpack.Unknown {
	if r == nil {
		return nil
	}
	return r.unknown
}

func (r *ObjectResult) At(path string) (tlpack.Value, bool) {
	if r == nil || r.object == nil {
		return tlpack.Value{}, false
	}
	return r.object.At(path)
}

// Dynamic converts the ObjectResult into a legacy tl.Dynamic representation.
func (r *ObjectResult) Dynamic() tl.Dynamic {
	if r == nil {
		return tl.Dynamic{}
	}
	if r.object != nil {
		return tlpack.ObjectToDynamic(r.object)
	}
	if r.scalar != nil {
		v, _ := tlpack.ValueToAny(r.scalar.value)
		return tl.Dynamic{Name: r.scalar.name, Fields: map[string]any{"value": v}}
	}
	if r.kind == tlpack.KindList || r.list != nil {
		items := make([]any, len(r.list))
		for i, item := range r.list {
			if converted, ok := tlpack.ValueToAny(item); ok {
				items[i] = converted
			}
		}
		return tl.Dynamic{Name: "Vector", Fields: map[string]any{"items": items}}
	}
	if r.unknown != nil {
		return tl.Dynamic{Name: "unknown", Fields: map[string]any{
			"_":    "unknownConstructor",
			"_cid": r.unknown.ID,
			"_raw": append([]byte(nil), r.unknown.Raw...),
		}}
	}
	return tl.Dynamic{}
}

// BuildObject constructs a method or nested constructor from this client's
// accepted schema snapshot without touching the connection lock or network.
func (x *Client) BuildObject(name string, fields map[string]tlpack.Value) (*tlpack.Object, error) {
	if x == nil || name == "" {
		return nil, ErrParam
	}
	return buildObject(x.ActiveSnapshot().Registry, name, fields)
}

// BuildAny constructs a method or nested constructor from native Go / JSON
// values using this client's accepted schema snapshot without waiting on I/O.
func (x *Client) BuildAny(name string, params Params) (*tlpack.Object, error) {
	if x == nil || name == "" {
		return nil, ErrParam
	}
	return buildAnyObject(x.ActiveSnapshot().Registry, name, params)
}

func buildObject(reg *tlpack.Registry, name string, fields map[string]tlpack.Value) (*tlpack.Object, error) {
	if reg == nil {
		return nil, ErrRPC
	}
	plan, ok := reg.PlanByName(name)
	if !ok {
		return nil, fmt.Errorf("%w: unknown declaration %q", ErrParam, name)
	}
	obj, err := reg.Build(name, fields)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrParam, err)
	}
	if _, err := tlpack.EncodedSize(obj); err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrParam, plan.Name, err)
	}
	return obj, nil
}

func buildAnyObject(reg *tlpack.Registry, name string, params Params) (*tlpack.Object, error) {
	if reg == nil {
		return nil, ErrRPC
	}
	plan, ok := reg.PlanByName(name)
	if !ok {
		return nil, fmt.Errorf("%w: unknown declaration %q", ErrParam, name)
	}
	obj, err := reg.BuildAny(name, map[string]any(params))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrParam, err)
	}
	if _, err := tlpack.EncodedSize(obj); err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrParam, plan.Name, err)
	}
	return obj, nil
}

// CallObject encodes and sends a pre-built tlpack.Object (from views.*,
// BuildObject, or BuildAny) and returns the decoded result owning its backing
// buffer. Any piggybacked push updates in sync mode are delivered to OnUpdate
// strictly AFTER releasing the session lock so handlers may invoke RPCs safely.
func (x *Client) CallObject(ctx context.Context, req *tlpack.Object) (*ObjectResult, error) {
	if x == nil || req == nil || req.Plan() == nil {
		return nil, ErrRPC
	}
	ctx, finish, err := x.operationContext(ctx)
	if err != nil {
		return nil, err
	}
	defer finish()
	if x.cdnOnly || x.mediaOnly {
		return x.callFileLaneObject(ctx, req)
	}
	resultType, err := req.ResultType()
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrParam, req.Plan().Name, err)
	}
	buf := requestBuffers.Get().(*requestBuffer)
	defer buf.release()
	snap := x.ActiveSnapshot()
	request, err := buf.encode(snap.Registry, req)
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrParam, req.Plan().Name, err)
	}
	release, err := x.lockSession(ctx, true)
	if err != nil {
		return nil, err
	}
	if current := x.ActiveSnapshot(); current.Epoch != snap.Epoch || current.Registry != snap.Registry || current.Layer != snap.Layer {
		snap = current
		request, err = buf.encode(snap.Registry, req)
		if err != nil {
			release()
			return nil, fmt.Errorf("%w: %s: %v", ErrParam, req.Plan().Name, err)
		}
	}
	res, pushed, callErr := x.exchangeObjectLocked(ctx, snap.Registry, request, resultType)
	release()
	x.dispatchPushedObjects(ctx, pushed)
	return res, callErr
}

func (x *Client) InvokeObject(ctx context.Context, name string, fields map[string]tlpack.Value) (*ObjectResult, error) {
	if x == nil {
		return nil, ErrRPC
	}
	if name == "" {
		return nil, ErrParam
	}
	ctx, finish, err := x.operationContext(ctx)
	if err != nil {
		return nil, err
	}
	defer finish()
	snap := x.ActiveSnapshot()
	buf := requestBuffers.Get().(*requestBuffer)
	defer buf.release()
	request, resultType, err := objectRequest(buf, snap.Registry, name, fields)
	if err != nil {
		return nil, err
	}
	release, err := x.lockSession(ctx, true)
	if err != nil {
		return nil, err
	}
	if current := x.ActiveSnapshot(); current.Epoch != snap.Epoch {
		// Schema adoption may have completed while this request awaited a slot.
		// Revalidate before transmitting and decode with the same held snapshot.
		snap = current
		request, resultType, err = objectRequest(buf, snap.Registry, name, fields)
		if err != nil {
			release()
			return nil, err
		}
	}
	res, pushed, callErr := x.exchangeObjectLocked(ctx, snap.Registry, request, resultType)
	release()
	x.dispatchPushedObjects(ctx, pushed)
	return res, callErr
}

// InvokeAny builds and invokes any Telegram API method directly by name using
// native Go / JSON parameter values (no generated types or hardcoded hashes).
func (x *Client) InvokeAny(ctx context.Context, name string, params Params) (*ObjectResult, error) {
	if x == nil {
		return nil, ErrRPC
	}
	if name == "" {
		return nil, ErrParam
	}
	ctx, finish, err := x.operationContext(ctx)
	if err != nil {
		return nil, err
	}
	defer finish()
	snap := x.ActiveSnapshot()
	buf := requestBuffers.Get().(*requestBuffer)
	defer buf.release()
	request, resultType, err := anyObjectRequest(buf, snap.Registry, name, params)
	if err != nil {
		return nil, err
	}
	release, err := x.lockSession(ctx, true)
	if err != nil {
		return nil, err
	}
	if current := x.ActiveSnapshot(); current.Epoch != snap.Epoch {
		snap = current
		request, resultType, err = anyObjectRequest(buf, snap.Registry, name, params)
		if err != nil {
			release()
			return nil, err
		}
	}
	res, pushed, callErr := x.exchangeObjectLocked(ctx, snap.Registry, request, resultType)
	release()
	x.dispatchPushedObjects(ctx, pushed)
	return res, callErr
}

func (x *Client) exchangeObjectLocked(ctx context.Context, reg *tlpack.Registry, request []byte, resultType string) (*ObjectResult, []*tlpack.Object, error) {
	requestID, messages, err := x.session.Exchange(ctx, request)
	if err != nil {
		return nil, nil, err
	}
	defer clearMessages(messages)
	pushed := x.collectPushMessages(messages, reg, requestID)
	for _, message := range messages {
		result, matched, err := x.decodeObjectRPCResult(message, requestID, reg, resultType)
		if err != nil {
			return nil, pushed, classifyDecodedError(matched, err)
		}
		if matched {
			return result, pushed, nil
		}
	}
	return nil, pushed, fmt.Errorf("%w: response did not match request", ErrRPC)
}

func (x *Client) callObjectLocked(ctx context.Context, reg *tlpack.Registry, req *tlpack.Object) (*ObjectResult, []*tlpack.Object, error) {
	resultType, err := req.ResultType()
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %s: %v", ErrParam, req.Plan().Name, err)
	}
	buf := requestBuffers.Get().(*requestBuffer)
	defer buf.release()
	request, err := buf.encode(reg, req)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %s: %v", ErrParam, req.Plan().Name, err)
	}
	return x.exchangeObjectLocked(ctx, reg, request, resultType)
}

func objectRequest(buf *requestBuffer, reg *tlpack.Registry, name string, fields map[string]tlpack.Value) ([]byte, string, error) {
	if reg == nil {
		return nil, "", ErrRPC
	}
	plan, ok := reg.PlanByName(name)
	if !ok || !plan.Function {
		return nil, "", fmt.Errorf("%w: unknown method %q", ErrParam, name)
	}
	obj, err := reg.Build(name, fields)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrParam, err)
	}
	resultType, err := obj.ResultType()
	if err != nil {
		return nil, "", fmt.Errorf("%w: %s: %v", ErrParam, name, err)
	}
	request, err := buf.encode(reg, obj)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %s: %v", ErrParam, name, err)
	}
	return request, resultType, nil
}

func anyObjectRequest(buf *requestBuffer, reg *tlpack.Registry, name string, params Params) ([]byte, string, error) {
	if reg == nil {
		return nil, "", ErrRPC
	}
	plan, ok := reg.PlanByName(name)
	if !ok || !plan.Function {
		return nil, "", fmt.Errorf("%w: unknown method %q", ErrParam, name)
	}
	clear(*buf)
	request, resultType, err := reg.EncodeAnyTo((*buf)[:0], name, map[string]any(params))
	if err != nil {
		return nil, "", fmt.Errorf("%w: %s: %v", ErrParam, name, err)
	}
	*buf = request
	return request, resultType, nil
}

func (x *Client) decodeObjectRPCResult(message []byte, requestID uint64, reg *tlpack.Registry, resultExpr string) (*ObjectResult, bool, error) {
	payload, matched := bootstrap.ResponsePayload(message, requestID)
	if !matched {
		return nil, false, nil
	}
	return x.decodeObjectResult(payload, reg, resultExpr)
}

func (x *Client) decodeObjectResult(data []byte, reg *tlpack.Registry, resultExpr string) (*ObjectResult, bool, error) {
	gzipPlan, hasGzip := reg.PlanByName("gzip_packed")
	if hasGzip && canBeResultWrapper(data, resultExpr) && binaryLittle(data[:4]) == gzipPlan.Constructor {
		plain, scratch, err := unwrapGzipResult(data, gzipPlan.Constructor, resultExpr)
		if err != nil {
			return nil, true, fmt.Errorf("%w: %w", ErrRPC, err)
		}
		defer clear(scratch)
		data = plain
	}
	limits := tlpack.DefaultLimits()
	if len(data) > limits.MaxInput {
		return nil, true, fmt.Errorf("%w: %w", ErrRPC, tlpack.ErrLimit)
	}
	// The error text is converted to an owned string before the wire expires.
	if plan, ok := reg.PlanByName("rpc_error"); ok && canBeResultWrapper(data, resultExpr) && binaryLittle(data[:4]) == plan.Constructor {
		resultExpr = plan.Result
		if resultExpr == "RpcError" {
			arena := rpcErrorArenas.Get().(*tlpack.Arena)
			obj, _, err := tlpack.DecodeWithArena(reg, data, limits, arena)
			if err != nil {
				return nil, true, fmt.Errorf("%w: cannot decode %q: %v", ErrRPC, resultExpr, err)
			}
			code, message, ok := rpcErrorFields(obj)
			if !ok {
				return nil, true, fmt.Errorf("%w: rpc_error did not decode (expect %q)", ErrRPC, resultExpr)
			}
			if obj.Len() == 2 {
				arena.Reset()
				rpcErrorArenas.Put(arena)
			}
			return nil, true, parseRPCError(int(code), message)
		}
	}
	// Returned values borrow this owned wire copy for their entire lifetime.
	owned := append([]byte(nil), data...)
	value, unknown, err := tlpack.DecodeResult(reg, owned, limits, resultExpr)
	if err != nil {
		return nil, true, fmt.Errorf("%w: cannot decode %q: %v", ErrRPC, resultExpr, err)
	}
	if unknown != nil {
		return &ObjectResult{unknown: unknown}, true, nil
	}
	if list, ok := value.List(); ok {
		return &ObjectResult{kind: tlpack.KindList, list: list}, true, nil
	}
	obj, ok := value.Object()
	if !ok {
		return &ObjectResult{scalar: &scalarResult{value: value, name: resultExpr}}, true, nil
	}
	if plan := obj.Plan(); plan != nil && plan.Name == "rpc_error" {
		number, text, ok := rpcErrorFields(obj)
		if !ok {
			return nil, true, fmt.Errorf("%w: rpc_error did not decode (expect %q)", ErrRPC, resultExpr)
		}
		return nil, true, parseRPCError(int(number), text)
	}
	return &ObjectResult{object: obj}, true, nil
}

var rpcErrorArenas = sync.Pool{New: func() any { return new(tlpack.Arena) }}

func rpcErrorFields(obj *tlpack.Object) (int32, string, bool) {
	code, _ := obj.Field("error_code")
	message, _ := obj.Field("error_message")
	n, codeOK := code.Int32()
	text, messageOK := message.String()
	return n, text, codeOK && messageOK
}

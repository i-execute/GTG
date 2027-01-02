package client

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/views"
)

var ErrRPC = errors.New("gtg: RPC response rejected")

type Transport uint8

const (
	Abridged Transport = iota
	Intermediate
	PaddedIntermediate
)

type ProxyConfig struct {
	Address string
	Secret  []byte
	Padded  bool
}

type Config struct {
	// UpdateBuffer enables continuous receiving and concurrent multiplexed RPCs
	// when positive (maximum 65536). Overflow terminates the stream explicitly.
	UpdateBuffer  int
	Endpoint      string
	Transport     Transport
	AuthKey       []byte
	ServerSalt    [8]byte
	TimeOffset    int64
	APIID         int
	APIHash       []byte
	DeviceModel   string
	SystemVersion string
	AppVersion    string
	Language      string
	DC            int
	Proxy         *ProxyConfig
	WS            *WSConfig
	// Schema optionally configures automatic schema resolution (ModePinned,
	// ModeTrack, ModeOffline with transactional cache and fallback).
	Schema *schema.ResolveOptions
	// SchemaLoader optionally applies a stateful schema.Loader during Dial.
	// If both SchemaLoader and Schema are nil, the embedded schema is used.
	SchemaLoader *schema.Loader

	skipSchemaRefresh bool
	cdnOnly           bool
	mediaOnly         bool
}

type WSConfig struct {
	DC int
}

type RPCError struct {
	Code      int
	Message   string
	FloodWait int
	MigrateDC int
}

func (x *RPCError) isFileMigration() bool {
	return x != nil && x.Code == 303 && x.MigrateDC > 0 && strings.HasPrefix(x.Message, "FILE_MIGRATE_")
}

func (x *RPCError) Error() string {
	if x == nil {
		return ""
	}
	return fmt.Sprintf("gtg: RPC %d %s", x.Code, x.Message)
}

type Client struct {
	mu            operationMutex
	lifetime      context.Context
	shutdown      context.CancelFunc
	session       *bootstrap.EncryptedSession
	stream        *bootstrap.Stream
	snapshot      atomic.Pointer[publishedSchema]
	onUpdate      atomic.Pointer[func(*tlpack.Object)]
	apiID         int
	apiHash       []byte
	deviceModel   string
	systemVersion string
	appVersion    string
	language      string
	initialized   bool
	cdnOnly       bool
	mediaOnly     bool
}

func Dial(ctx context.Context, config Config) (*Client, error) {
	if ctx == nil {
		return nil, ErrParam
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if (config.Proxy != nil && config.WS != nil) || len(config.AuthKey) != 256 || config.UpdateBuffer < 0 || config.UpdateBuffer > 65536 {
		return nil, ErrRPC
	}
	var session *bootstrap.EncryptedSession
	var err error
	if config.Proxy != nil {
		if config.DC == 0 {
			return nil, ErrRPC
		}
		proxyConfig := bootstrap.ProxyOptions{Address: config.Proxy.Address, Secret: config.Proxy.Secret, DC: config.DC, Padded: config.Proxy.Padded}
		session, err = bootstrap.DialProxyExistingAuth(ctx, config.Endpoint, bootstrap.Transport(config.Transport), config.AuthKey, config.ServerSalt, config.TimeOffset, proxyConfig)
	} else if config.WS != nil {
		if config.WS.DC == 0 {
			return nil, ErrRPC
		}
		session, err = bootstrap.DialWebSocketExistingAuth(ctx, config.WS.DC, bootstrap.Transport(config.Transport), config.AuthKey, config.ServerSalt, config.TimeOffset)
	} else {
		if config.Endpoint == "" {
			return nil, ErrRPC
		}
		session, err = bootstrap.DialExistingAuth(ctx, config.Endpoint, bootstrap.Transport(config.Transport), config.AuthKey, config.ServerSalt, config.TimeOffset)
	}
	if err != nil {
		return nil, err
	}
	client := &Client{
		session:       session,
		cdnOnly:       config.cdnOnly,
		mediaOnly:     config.mediaOnly,
		apiID:         config.APIID,
		apiHash:       append([]byte(nil), config.APIHash...),
		deviceModel:   config.DeviceModel,
		systemVersion: config.SystemVersion,
		appVersion:    config.AppVersion,
		language:      config.Language,
	}
	client.lifetime, client.shutdown = context.WithCancel(context.Background())
	client.snapshot.Store(builtinSnapshot())
	if config.SchemaLoader != nil {
		if _, err := config.SchemaLoader.Apply(ctx, client); err != nil {
			_ = client.Close()
			return nil, err
		}
	} else if config.Schema != nil {
		if _, err := client.SyncSchema(ctx, *config.Schema); err != nil {
			_ = client.Close()
			return nil, err
		}
	}
	if config.UpdateBuffer > 0 {
		if config.cdnOnly || config.mediaOnly {
			client.stream, err = session.StartRPCOnlyStream(config.UpdateBuffer)
		} else {
			client.stream, err = session.StartStream(config.UpdateBuffer)
		}
		if err != nil {
			_ = client.Close()
			return nil, err
		}
	}
	startSchemaRefresh(client.lifetime, config, client)
	return client, nil
}

// OnUpdate registers a callback invoked whenever unsolicited update objects
// arrive (piggybacked in sync RPC containers or via PollPush). Callbacks are
// always executed AFTER releasing the client's operation lock so handlers may
// safely invoke RPC methods on the same client.
func (x *Client) OnUpdate(fn func(*tlpack.Object)) {
	if x == nil || x.cdnOnly || x.mediaOnly {
		return
	}
	if fn == nil {
		x.onUpdate.Store(nil)
		return
	}
	x.onUpdate.Store(&fn)
}

func (x *Client) collectPushMessages(messages [][]byte, reg *tlpack.Registry, excludeReqID uint64) []*tlpack.Object {
	cb := x.onUpdate.Load()
	if cb == nil || *cb == nil {
		return nil
	}
	var collected []*tlpack.Object
	for _, msg := range messages {
		if len(msg) < 4 {
			continue
		}
		if excludeReqID != 0 {
			if _, matched := bootstrap.ResponsePayload(msg, excludeReqID); matched {
				continue
			}
		}
		cid := binaryLittle(msg[:4])
		if isMTProtoServiceCID(cid) {
			continue
		}
		owned := append([]byte(nil), msg...)
		obj, _, err := tlpack.DecodeWith(reg, owned, tlpack.DefaultLimits())
		if err != nil || obj == nil {
			clear(owned)
			continue
		}
		collected = append(collected, obj)
	}
	return collected
}

func (x *Client) dispatchPushedObjects(ctx context.Context, objects []*tlpack.Object) {
	if len(objects) == 0 {
		return
	}
	if queue, ok := ctx.Value(managedUpdatesKey{}).(*[]*tlpack.Object); ok {
		*queue = append(*queue, objects...)
		return
	}
	x.deliverPushedObjects(objects)
}

func (x *Client) deliverPushedObjects(objects []*tlpack.Object) {
	if len(objects) == 0 {
		return
	}
	cb := x.onUpdate.Load()
	if cb == nil || *cb == nil {
		return
	}
	fn := *cb
	for _, obj := range objects {
		fn(obj)
	}
}

func isMTProtoServiceCID(cid uint32) bool {
	switch cid {
	case 0xedab447b, // bad_server_salt
		0xa7eff811, // bad_msg_notification
		0x9ec20908, // new_session_created
		0x62d6b459, // msgs_ack
		0xae500895, // future_salts
		0x347773c5, // pong
		0xf35c6d01: // rpc_result
		return true
	}
	return false
}

// PollPush drains one pending update from the continuous stream (if enabled)
// and dispatches it to OnUpdate outside any lock. If ctx expires with no update
// ready, it returns nil. When UpdateBuffer is 0, it returns ErrUpdatesDisabled.
func (x *Client) PollPush(ctx context.Context) error {
	if x == nil || ctx == nil {
		return ErrRPC
	}
	res, err := x.NextUpdate(ctx)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil
		}
		return err
	}
	if obj := res.Object(); obj != nil {
		x.dispatchPushedObjects(ctx, []*tlpack.Object{obj})
	}
	return nil
}

// DiagSnapshot returns secret-free post-framing diagnostic ring entries from
// the underlying MTProto 2 session.
func (x *Client) DiagSnapshot() []FrameDiag {
	if x == nil {
		return nil
	}
	if err := x.mu.RLockContext(context.Background()); err != nil {
		return nil
	}
	sess := x.session
	x.mu.RUnlock()
	if sess == nil {
		return nil
	}
	return sess.DiagSnapshot()
}

func (x *Client) syncSocketDiscarded() bool {
	_ = x.mu.RLockContext(context.Background())
	defer x.mu.RUnlock()
	return x.stream == nil && x.session.SocketDiscarded()
}

func (x *Client) supportsConcurrent() bool {
	if x == nil {
		return false
	}
	_ = x.mu.RLockContext(context.Background())
	defer x.mu.RUnlock()
	return x.stream != nil
}

func (x *Client) Close() error {
	if x == nil {
		return nil
	}
	if x.shutdown != nil {
		x.shutdown()
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.session == nil {
		return nil
	}
	err := x.session.Close()
	x.session = nil
	x.stream = nil
	clear(x.apiHash)
	x.apiHash = nil
	return err
}

func (x *Client) Ping(id uint64) error {
	return x.PingContext(context.Background(), id)
}

func (x *Client) PingContext(ctx context.Context, id uint64) error {
	if x == nil {
		return ErrRPC
	}
	ctx, finish, err := x.operationContext(ctx)
	if err != nil {
		return err
	}
	defer finish()
	release, err := x.lockSession(ctx, false)
	if err != nil {
		return err
	}
	defer release()
	return x.session.PingContext(ctx, id)
}

func (x *Client) SessionState() (salt [8]byte, offset int64, ok bool) {
	if x == nil {
		return [8]byte{}, 0, false
	}
	_ = x.mu.RLockContext(context.Background())
	defer x.mu.RUnlock()
	if x.session == nil {
		return [8]byte{}, 0, false
	}
	return x.session.Salt(), x.session.TimeOffset(), true
}

func (x *Client) Call(ctx context.Context, request tl.Dynamic) (tl.Dynamic, error) {
	return x.callAtSchema(ctx, nil, request)
}

func (x *Client) callAtSchema(ctx context.Context, expected *SchemaSnapshot, request tl.Dynamic) (tl.Dynamic, error) {
	return x.callAtSchemaRecorded(ctx, expected, request, nil)
}

func (x *Client) callAtSchemaRecorded(ctx context.Context, expected *SchemaSnapshot, request tl.Dynamic, decoded **tl.Schema) (tl.Dynamic, error) {
	if x == nil {
		return tl.Dynamic{}, ErrRPC
	}
	ctx, finish, err := x.operationContext(ctx)
	if err != nil {
		return tl.Dynamic{}, err
	}
	defer finish()
	if expected != nil && x.currentSnapshot().SchemaSnapshot != *expected {
		return tl.Dynamic{}, ErrSchemaChanged
	}
	release, err := x.lockSession(ctx, true)
	if err != nil {
		return tl.Dynamic{}, err
	}
	snap := x.ActiveSnapshot()
	if expected != nil && *snap != *expected {
		release()
		return tl.Dynamic{}, ErrSchemaChanged
	}
	res, pushed, callErr := x.callRaw(ctx, snap, request, expected != nil)
	if callErr == nil && decoded != nil {
		*decoded = snap.Schema
	}
	release()
	x.dispatchPushedObjects(ctx, pushed)
	return res, callErr
}

func (x *Client) wrapInitRequest(snap *SchemaSnapshot, query *tlpack.Object) (*tlpack.Object, error) {
	if x.apiID <= 0 || x.apiID > math.MaxInt32 {
		return nil, ErrRPC
	}
	device := x.deviceModel
	if device == "" {
		device = "GTG"
	}
	system := x.systemVersion
	if system == "" {
		system = "Go"
	}
	version := x.appVersion
	if version == "" {
		version = "0.2"
	}
	language := x.language
	if language == "" {
		language = "en"
	}
	connection, err := views.InitConnection(snap.Registry, int32(x.apiID), device, system, version, language, query)
	if err != nil {
		return nil, err
	}
	return views.InvokeWithLayer(snap.Registry, int32(snap.Layer), connection)
}

func (x *Client) initialize(ctx context.Context) ([]*tlpack.Object, error) {
	snap := x.ActiveSnapshot()
	query, err := views.HelpGetConfig(snap.Registry)
	if err != nil {
		return nil, err
	}
	wrapped, err := x.wrapInitRequest(snap, query)
	if err != nil {
		return nil, err
	}
	_, pushed, err := x.callObjectLocked(ctx, snap.Registry, wrapped)
	if err == nil {
		x.initialized = true
	}
	return pushed, err
}

func (x *Client) AuthorizeBot(ctx context.Context, token []byte) (tl.Dynamic, error) {
	if x == nil || x.cdnOnly || x.mediaOnly || len(token) == 0 {
		return tl.Dynamic{}, ErrRPC
	}
	ctx, finish, err := x.operationContext(ctx)
	if err != nil {
		return tl.Dynamic{}, err
	}
	defer finish()
	if err := x.mu.LockContext(ctx); err != nil {
		return tl.Dynamic{}, err
	}
	var initial []*tlpack.Object
	release := func() {
		x.mu.Unlock()
		x.dispatchPushedObjects(ctx, initial)
	}
	if x.session == nil || len(x.apiHash) == 0 {
		release()
		return tl.Dynamic{}, ErrRPC
	}
	if !x.initialized {
		if initial, err = x.initialize(ctx); err != nil {
			release()
			return tl.Dynamic{}, err
		}
	}
	if x.apiID <= 0 || x.apiID > math.MaxInt32 {
		release()
		return tl.Dynamic{}, ErrRPC
	}
	snap := x.ActiveSnapshot()
	req, err := views.AuthImportBotAuthorization(snap.Registry, int32(x.apiID), string(x.apiHash), string(token))
	if err != nil {
		release()
		return tl.Dynamic{}, err
	}
	res, pushed, callErr := x.callObjectLocked(ctx, snap.Registry, req)
	if callErr == nil {
		clear(x.apiHash)
		x.apiHash = nil
	}
	release()
	x.dispatchPushedObjects(ctx, pushed)
	if callErr != nil {
		return tl.Dynamic{}, callErr
	}
	return res.Dynamic(), nil
}

func (x *Client) GetMe(ctx context.Context) (tl.Dynamic, error) {
	reg := x.registryNow()
	self, err := views.InputUserSelf(reg)
	if err != nil {
		return tl.Dynamic{}, err
	}
	req, err := views.UsersGetFullUser(reg, self)
	if err != nil {
		return tl.Dynamic{}, err
	}
	res, err := x.CallObject(ctx, req)
	if err != nil {
		return tl.Dynamic{}, err
	}
	return res.Dynamic(), nil
}

// GetMeUser fetches the current account via users.getUsers(inputUserSelf)
// and returns it as a typed views.User.
func (x *Client) GetMeUser(ctx context.Context) (views.User, error) {
	reg := x.registryNow()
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

// GetConfig fetches help.getConfig and returns a typed views.Config.
func (x *Client) GetConfig(ctx context.Context) (views.Config, error) {
	reg := x.registryNow()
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

// ExportAuthorization exports authorization bytes for migrating/opening a lane
// on targetDC.
func (x *Client) ExportAuthorization(ctx context.Context, targetDC int) (views.ExportedAuthorization, error) {
	if targetDC <= 0 {
		return views.ExportedAuthorization{}, ErrParam
	}
	reg := x.registryNow()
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

// ImportAuthorization imports exported authorization bytes on this connection.
func (x *Client) ImportAuthorization(ctx context.Context, id int64, data []byte) (views.Authorization, error) {
	if id == 0 || len(data) == 0 {
		return views.Authorization{}, ErrParam
	}
	reg := x.registryNow()
	req, err := views.AuthImportAuthorization(reg, id, data)
	if err != nil {
		return views.Authorization{}, err
	}
	res, err := x.CallObject(ctx, req)
	if err != nil {
		return views.Authorization{}, err
	}
	authz, ok := views.AuthorizationOf(res.Object())
	if !ok {
		return views.Authorization{}, ErrRPC
	}
	return authz, nil
}

func (x *Client) callRaw(ctx context.Context, snap *SchemaSnapshot, request tl.Dynamic, strict bool) (tl.Dynamic, []*tlpack.Object, error) {
	expect, err := snap.Schema.MethodResult(request)
	if err != nil {
		return tl.Dynamic{}, nil, fmt.Errorf("%w: %v", ErrParam, err)
	}
	var encoded []byte
	if strict {
		encoded, err = snap.Schema.EncodeStrict(request)
	} else {
		encoded, err = snap.Schema.Encode(request)
	}
	if err != nil {
		return tl.Dynamic{}, nil, fmt.Errorf("%w: %w", ErrParam, err)
	}
	defer clear(encoded)
	requestID, messages, err := x.session.Exchange(ctx, encoded)
	if err != nil {
		return tl.Dynamic{}, nil, err
	}
	defer clearMessages(messages)
	pushed := x.collectPushMessages(messages, snap.Registry, requestID)
	for _, message := range messages {
		response, matched, err := x.decodeRPCResultWith(snap.Schema, message, requestID, expect)
		if err != nil {
			return tl.Dynamic{}, pushed, classifyDecodedError(matched, err)
		}
		if matched {
			return response, pushed, nil
		}
	}
	return tl.Dynamic{}, pushed, fmt.Errorf("%w: response did not match request", ErrRPC)
}

func (x *Client) decodeRPCResult(message []byte, requestID uint64, expect string) (tl.Dynamic, bool, error) {
	return x.decodeRPCResultWith(x.schemaNow(), message, requestID, expect)
}

func (x *Client) decodeRPCResultWith(s *tl.Schema, message []byte, requestID uint64, expect string) (tl.Dynamic, bool, error) {
	payload, matched := bootstrap.ResponsePayload(message, requestID)
	if !matched {
		return tl.Dynamic{}, false, nil
	}
	return x.decodeResultWith(s, payload, expect)
}

func (x *Client) decodeResult(data []byte, expect string) (tl.Dynamic, bool, error) {
	return x.decodeResultWith(x.schemaNow(), data, expect)
}

func (x *Client) decodeResultWith(s *tl.Schema, data []byte, expect string) (tl.Dynamic, bool, error) {
	gzipPacked, hasGzip := s.Header("gzip_packed")
	if hasGzip && canBeResultWrapper(data, expect) && binaryLittle(data[:4]) == gzipPacked.Constructor {
		plain, scratch, err := unwrapGzipResult(data, gzipPacked.Constructor, expect)
		if err != nil {
			return tl.Dynamic{}, true, fmt.Errorf("%w: %w", ErrRPC, err)
		}
		defer clear(scratch)
		data = plain
	}
	if rpcErr, ok := s.Header("rpc_error"); ok && canBeResultWrapper(data, expect) && binaryLittle(data[:4]) == rpcErr.Constructor {
		expect = rpcErr.Result
	}
	value, unknown, err := s.DecodeExpect(data, expect)
	if err != nil {
		return tl.Dynamic{}, true, fmt.Errorf("%w: cannot decode %q: %v", ErrRPC, expect, err)
	}
	if unknown != nil {
		name := expect
		if name == "" {
			name = "unknown"
		}
		return tl.Dynamic{Name: name, Fields: map[string]any{
			"_":    "unknownConstructor",
			"_cid": unknown.Constructor,
			"_raw": append([]byte(nil), unknown.Data...),
		}}, true, nil
	}
	decoded, ok := value.(tl.Dynamic)
	if !ok {
		if items, ok := value.([]any); ok {
			return tl.Dynamic{Name: expect, Fields: map[string]any{"items": items}}, true, nil
		}
		return tl.Dynamic{Name: expect, Fields: map[string]any{"value": value}}, true, nil
	}
	if decoded.Name == "rpc_error" {
		code, ok := decoded.Fields["error_code"].(int32)
		if !ok {
			return tl.Dynamic{}, true, fmt.Errorf("%w: rpc_error code did not decode (expect %q)", ErrRPC, expect)
		}
		message, ok := decoded.Fields["error_message"].(string)
		if !ok {
			return tl.Dynamic{}, true, fmt.Errorf("%w: rpc_error message did not decode (expect %q)", ErrRPC, expect)
		}
		return tl.Dynamic{}, true, parseRPCError(int(code), message)
	}
	return decoded, true, nil
}

func parseRPCError(code int, message string) error {
	result := &RPCError{Code: code, Message: message}
	for _, prefix := range []string{"FLOOD_WAIT_", "FLOOD_PREMIUM_WAIT_", "SLOWMODE_WAIT_"} {
		if strings.HasPrefix(message, prefix) {
			result.FloodWait = positiveErrorNumber(strings.TrimPrefix(message, prefix))
			return result
		}
	}
	for _, prefix := range []string{"PHONE_MIGRATE_", "NETWORK_MIGRATE_", "USER_MIGRATE_", "BOT_MIGRATE_", "FILE_MIGRATE_"} {
		if strings.HasPrefix(message, prefix) {
			result.MigrateDC = positiveErrorNumber(strings.TrimPrefix(message, prefix))
			return result
		}
	}
	return result
}

func positiveErrorNumber(s string) int {
	n, err := strconv.ParseUint(s, 10, 31)
	if err != nil {
		return 0
	}
	return int(n)
}

func tlBytes(data []byte) ([]byte, error) {
	if len(data) < 1 {
		return nil, ErrRPC
	}
	length := int(data[0])
	header := 1
	position := 1
	if length == 254 {
		if len(data) < 4 {
			return nil, ErrRPC
		}
		length = int(data[1]) | int(data[2])<<8 | int(data[3])<<16
		header = 4
		position = 4
	} else if length == 255 {
		return nil, ErrRPC
	}
	padding := (4 - (length+header)&3) & 3
	if length < 0 || len(data) != header+length+padding {
		return nil, ErrRPC
	}
	for _, value := range data[position+length:] {
		if value != 0 {
			return nil, ErrRPC
		}
	}
	return append([]byte(nil), data[position:position+length]...), nil
}

func binaryLittle(data []byte) uint32 {
	return uint32(data[0]) | uint32(data[1])<<8 | uint32(data[2])<<16 | uint32(data[3])<<24
}

func binaryLittle64(data []byte) uint64 {
	return uint64(binaryLittle(data)) | uint64(binaryLittle(data[4:]))<<32
}

func clearMessages(messages [][]byte) {
	for _, message := range messages {
		clear(message)
	}
}

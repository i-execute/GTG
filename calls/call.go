package calls

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"github.com/i-execute/GTG/internal/mask"
	"io"
	"math/big"
	"sync"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/tl"
)

var ErrCall = errors.New("gtg: call signaling rejected")
var ErrDiscardUnconfirmed = fmt.Errorf("%w: discard has not been acknowledged", ErrCall)

type Invoker interface {
	Call(ctx context.Context, request tl.Dynamic) (tl.Dynamic, error)
}

type State uint8

const (
	StateNew State = iota
	StateRequested
	StateAccepted
	StateConfirmed
	StateActive
	StateDiscarded
)

type Protocol struct {
	UDPP2P          bool
	UDPReflector    bool
	MinLayer        int32
	MaxLayer        int32
	LibraryVersions []string
}

func DefaultProtocol() Protocol {
	return Protocol{
		UDPP2P:          true,
		UDPReflector:    true,
		MinLayer:        1,
		MaxLayer:        65535,
		LibraryVersions: []string{"2.4.4"},
	}
}

func (p Protocol) dynamic() tl.Dynamic {
	versions := make([]any, 0, len(p.LibraryVersions))
	for _, version := range p.LibraryVersions {
		versions = append(versions, version)
	}
	flags := int32(0)
	if p.UDPP2P {
		flags |= 1
	}
	if p.UDPReflector {
		flags |= 2
	}
	return tl.Dynamic{
		Name: mask.PhoneCallProtocol.String(),
		Fields: map[string]any{
			"flags":            flags,
			"udp_p2p":          p.UDPP2P,
			"udp_reflector":    p.UDPReflector,
			"min_layer":        p.MinLayer,
			"max_layer":        p.MaxLayer,
			"library_versions": versions,
		},
	}
}

type Call struct {
	mu                 sync.Mutex
	invoker            Invoker
	state              State
	discardUnconfirmed bool
	outgoing           bool
	callID             int64
	accessHash         int64
	adminID            int64
	participantID      int64
	group              core.DHGroup
	exponent           *big.Int
	gA                 []byte
	gAHash             [sha256.Size]byte
	gB                 []byte
	authKey            []byte
	fingerprint        [8]byte
	protocol           Protocol
	video              bool
	rng                io.Reader
}

func RequestCall(ctx context.Context, invoker Invoker, user tl.Dynamic, video bool, protocol Protocol, rng io.Reader) (*Call, error) {
	if invoker == nil || user.Name == "" {
		return nil, ErrCall
	}
	if rng == nil {
		rng = rand.Reader
	}
	group, serverRandom, err := requestDHConfig(ctx, invoker)
	if err != nil {
		return nil, err
	}
	exponent, gA, err := group.Generate(rng)
	if err != nil {
		return nil, err
	}
	if err := group.MixServerRandom(exponent, serverRandom); err != nil {
		return nil, err
	}
	gA = dhPublic(group, exponent)
	var random [4]byte
	if _, err := io.ReadFull(rng, random[:]); err != nil {
		return nil, err
	}
	randomID := int32(binary.LittleEndian.Uint32(random[:]))
	call := &Call{
		invoker:  invoker,
		state:    StateRequested,
		outgoing: true,
		group:    group,
		exponent: exponent,
		gA:       gA,
		protocol: protocol,
		video:    video,
		rng:      rng,
	}
	call.gAHash = gAHash(gA)
	result, err := invoker.Call(ctx, tl.Dynamic{
		Name: mask.PhoneRequestCall.String(),
		Fields: map[string]any{
			"video":     video,
			"user_id":   user,
			"random_id": randomID,
			"g_a_hash":  call.gAHash[:],
			"protocol":  protocol.dynamic(),
		},
	})
	if err != nil {
		return nil, err
	}
	phoneCall, err := unwrapPhoneCall(result)
	if err != nil {
		return nil, err
	}
	if err := call.absorb(phoneCall, "phoneCallWaiting"); err != nil {
		return nil, err
	}
	return call, nil
}

func AcceptCall(ctx context.Context, invoker Invoker, requested tl.Dynamic, protocol Protocol, rng io.Reader) (*Call, error) {
	if invoker == nil || requested.Name != mask.PhoneCallRequested.String() || len(fieldBytes(requested, "g_a_hash")) != sha256.Size {
		return nil, ErrCall
	}
	if rng == nil {
		rng = rand.Reader
	}
	group, serverRandom, err := requestDHConfig(ctx, invoker)
	if err != nil {
		return nil, err
	}
	exponent, gB, err := group.Generate(rng)
	if err != nil {
		return nil, err
	}
	if err := group.MixServerRandom(exponent, serverRandom); err != nil {
		return nil, err
	}
	gB = dhPublic(group, exponent)
	call := &Call{
		invoker:       invoker,
		state:         StateAccepted,
		outgoing:      false,
		callID:        fieldInt64(requested, "id"),
		accessHash:    fieldInt64(requested, "access_hash"),
		adminID:       fieldInt64(requested, "admin_id"),
		participantID: fieldInt64(requested, "participant_id"),
		group:         group,
		exponent:      exponent,
		gB:            gB,
		protocol:      protocol,
		rng:           rng,
	}
	copy(call.gAHash[:], fieldBytes(requested, "g_a_hash"))
	call.video = flagSet(requested, 6)
	result, err := invoker.Call(ctx, tl.Dynamic{
		Name: mask.PhoneAcceptCall.String(),
		Fields: map[string]any{
			"peer":     call.inputPeer(),
			"g_b":      gB,
			"protocol": protocol.dynamic(),
		},
	})
	if err != nil {
		return nil, err
	}
	phoneCall, err := unwrapPhoneCall(result)
	if err != nil {
		return nil, err
	}
	if err := call.absorb(phoneCall, "phoneCallAccepted"); err != nil {
		return nil, err
	}
	return call, nil
}

func (x *Call) OnAccepted(gB []byte) error {
	if x == nil {
		return ErrCall
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.state != StateRequested || x.exponent == nil {
		return ErrCall
	}
	shared, err := x.group.SharedFromBytes(gB, x.exponent.Bytes())
	if err != nil {
		return err
	}
	x.gB = append([]byte(nil), gB...)
	x.authKey = shared
	x.fingerprint = fingerprintOf(shared)
	x.state = StateConfirmed
	return nil
}

func (x *Call) Confirm(ctx context.Context) error {
	if x == nil {
		return ErrCall
	}
	x.mu.Lock()
	if x.state != StateConfirmed || x.authKey == nil {
		x.mu.Unlock()
		return ErrCall
	}
	fingerprint := int64(binary.LittleEndian.Uint64(x.fingerprint[:]))
	gA := x.gA
	request := tl.Dynamic{
		Name: mask.PhoneConfirmCall.String(),
		Fields: map[string]any{
			"peer":            x.inputPeerLocked(),
			"g_a":             gA,
			"key_fingerprint": fingerprint,
			"protocol":        x.protocol.dynamic(),
		},
	}
	x.mu.Unlock()
	result, err := x.invoker.Call(ctx, request)
	if err != nil {
		return err
	}
	phoneCall, err := unwrapPhoneCall(result)
	if err != nil {
		return err
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.state != StateConfirmed {
		return ErrCall
	}
	if err := x.absorbLocked(phoneCall, mask.PhoneCall.String()); err != nil {
		return err
	}
	x.state = StateActive
	return nil
}

func (x *Call) OnConfirmed(gA []byte, fingerprint int64) error {
	if x == nil {
		return ErrCall
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.state != StateAccepted || x.exponent == nil {
		return ErrCall
	}
	if gAHash(gA) != x.gAHash {
		return fmt.Errorf("%w: g_a hash mismatch", ErrCall)
	}
	peer, err := x.group.ValidatePeer(gA)
	if err != nil {
		return err
	}
	shared, err := x.group.Shared(peer, x.exponent)
	if err != nil {
		return err
	}
	got := fingerprintOf(shared)
	if fingerprint != int64(binary.LittleEndian.Uint64(got[:])) {
		clear(shared)
		return fmt.Errorf("%w: key fingerprint mismatch", ErrCall)
	}
	x.gA = append([]byte(nil), gA...)
	x.authKey = shared
	x.fingerprint = got
	x.state = StateActive
	return nil
}

func (x *Call) Received(ctx context.Context) error {
	if x == nil {
		return ErrCall
	}
	x.mu.Lock()
	if x.invoker == nil || x.callID == 0 || x.state == StateDiscarded {
		x.mu.Unlock()
		return ErrCall
	}
	invoker := x.invoker
	request := tl.Dynamic{Name: mask.PhoneReceivedCall.String(), Fields: map[string]any{"peer": x.inputPeerLocked()}}
	x.mu.Unlock()
	_, err := invoker.Call(ctx, request)
	return err
}

func (x *Call) Discard(ctx context.Context, duration int32, reason tl.Dynamic, connectionID int64) error {
	if x == nil {
		return ErrCall
	}
	x.mu.Lock()
	if x.invoker == nil || x.callID == 0 {
		x.mu.Unlock()
		return ErrCall
	}
	if x.state == StateDiscarded {
		pending := x.discardUnconfirmed
		x.mu.Unlock()
		if pending {
			return ErrDiscardUnconfirmed
		}
		return nil
	}
	request := tl.Dynamic{
		Name: mask.PhoneDiscardCall.String(),
		Fields: map[string]any{
			"video":         x.video,
			"peer":          x.inputPeerLocked(),
			"duration":      duration,
			"reason":        reason,
			"connection_id": connectionID,
		},
	}
	x.discardLocked(false)
	x.mu.Unlock()
	_, err := x.invoker.Call(ctx, request)
	if err == nil {
		x.mu.Lock()
		x.discardUnconfirmed = false
		x.mu.Unlock()
	}
	return err
}

func (x *Call) SendSignalingData(ctx context.Context, data []byte) error {
	if x == nil {
		return ErrCall
	}
	x.mu.Lock()
	if x.state != StateActive || x.invoker == nil {
		x.mu.Unlock()
		return ErrCall
	}
	request := tl.Dynamic{
		Name:   mask.PhoneSendSignalingData.String(),
		Fields: map[string]any{"peer": x.inputPeerLocked(), "data": data},
	}
	x.mu.Unlock()
	_, err := x.invoker.Call(ctx, request)
	return err
}

func (x *Call) OnSignalingData(data []byte) []byte {
	if x == nil {
		return nil
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.state != StateActive {
		return nil
	}
	out := make([]byte, len(data))
	copy(out, data)
	return out
}

func (x *Call) OnDiscarded(value tl.Dynamic) error {
	if x == nil {
		return ErrCall
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if value.Name != mask.PhoneCallDiscarded.String() || x.callID == 0 || fieldInt64(value, "id") != x.callID {
		return ErrCall
	}
	x.discardLocked(true)
	return nil
}

func (x *Call) discardLocked(confirmed bool) {
	x.discardUnconfirmed = !confirmed
	x.state = StateDiscarded
	clear(x.authKey)
	x.authKey = nil
	x.fingerprint = [8]byte{}
	x.exponent = nil
	x.gA, x.gB = nil, nil
}

func (x *Call) State() State {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.state
}

func (x *Call) CallID() int64 {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.callID
}

func (x *Call) Fingerprint() ([8]byte, error) {
	if x == nil {
		return [8]byte{}, ErrCall
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.authKey == nil {
		return [8]byte{}, ErrCall
	}
	return x.fingerprint, nil
}

func (x *Call) AuthKey() ([]byte, error) {
	if x == nil {
		return nil, ErrCall
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.authKey == nil {
		return nil, ErrCall
	}
	out := make([]byte, len(x.authKey))
	copy(out, x.authKey)
	return out, nil
}

func (x *Call) inputPeer() tl.Dynamic {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.inputPeerLocked()
}

func (x *Call) inputPeerLocked() tl.Dynamic {
	return tl.Dynamic{
		Name: mask.InputPhoneCall.String(),
		Fields: map[string]any{
			"id":          x.callID,
			"access_hash": x.accessHash,
		},
	}
}

func (x *Call) absorb(value tl.Dynamic, expected string) error {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.absorbLocked(value, expected)
}

func (x *Call) absorbLocked(value tl.Dynamic, expected string) error {
	id := fieldInt64(value, "id")
	if id == 0 || (x.callID != 0 && id != x.callID) {
		return ErrCall
	}
	if value.Name == mask.PhoneCallDiscarded.String() {
		x.discardLocked(true)
		return ErrCall
	}
	if value.Name != expected {
		return fmt.Errorf("%w: %s", ErrCall, value.Name)
	}
	if x.callID == 0 {
		x.callID = id
		x.accessHash = fieldInt64(value, "access_hash")
		x.adminID = fieldInt64(value, "admin_id")
		x.participantID = fieldInt64(value, "participant_id")
	}
	return nil
}

func gAHash(gA []byte) [sha256.Size]byte {
	return sha256.Sum256(gA)
}

func fingerprintOf(authKey []byte) [8]byte {
	value, _ := core.AuthorizationKeyID(authKey)
	return value
}

func dhPublic(group core.DHGroup, exponent *big.Int) []byte {
	public := new(big.Int).Exp(group.G, exponent, group.P)
	return core.DHPad(public.Bytes())
}

func unwrapPhoneCall(value tl.Dynamic) (tl.Dynamic, error) {
	if value.Name == mask.PhonePhoneCall.String() {
		inner, ok := value.Fields["phone_call"].(tl.Dynamic)
		if !ok {
			return tl.Dynamic{}, ErrCall
		}
		return inner, nil
	}
	return value, nil
}

func requestDHConfig(ctx context.Context, invoker Invoker) (core.DHGroup, []byte, error) {
	result, err := invoker.Call(ctx, tl.Dynamic{
		Name:   mask.MessagesGetDhConfig.String(),
		Fields: map[string]any{"version": int32(0), "random_length": int32(256)},
	})
	if err != nil {
		return core.DHGroup{}, nil, err
	}
	if result.Name == mask.MessagesDhConfigNotModified.String() {
		return core.KnownDHGroup(), fieldBytes(result, "random"), nil
	}
	if result.Name != mask.MessagesDhConfig.String() {
		return core.DHGroup{}, nil, ErrCall
	}
	group, err := core.DHGroupFrom(int(fieldInt32(result, "g")), fieldBytes(result, "p"))
	if err != nil {
		return core.DHGroup{}, nil, err
	}
	if err := group.Validate(); err != nil {
		return core.DHGroup{}, nil, err
	}
	return group, fieldBytes(result, "random"), nil
}

func fieldInt32(value tl.Dynamic, name string) int32 {
	switch raw := value.Fields[name].(type) {
	case int32:
		return raw
	case int:
		return int32(raw)
	case int64:
		return int32(raw)
	}
	return 0
}

func fieldInt64(value tl.Dynamic, name string) int64 {
	switch raw := value.Fields[name].(type) {
	case int64:
		return raw
	case int32:
		return int64(raw)
	case int:
		return int64(raw)
	}
	return 0
}

func fieldBytes(value tl.Dynamic, name string) []byte {
	raw, _ := value.Fields[name].([]byte)
	return raw
}

func flagSet(value tl.Dynamic, bit int) bool {
	flags := int64(fieldInt32(value, "flags"))
	return flags&(1<<uint(bit)) != 0
}

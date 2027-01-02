package secret

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"github.com/i-execute/GTG/internal/mask"
	"io"
	"math/big"
	"sync"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/tl"
)

type Invoker interface {
	Call(ctx context.Context, request tl.Dynamic) (tl.Dynamic, error)
}

type State uint8

const (
	StateNew State = iota
	StateWaiting
	StateRequested
	StateActive
	StateDiscarded
)

type Decoded struct {
	RandomID int64
	Text     string
	Media    tl.Dynamic
	TTL      int32
	Action   tl.Dynamic
	InSeq    int32
	OutSeq   int32
}

type Chat struct {
	mu            sync.Mutex
	invoker       Invoker
	state         State
	direction     core.SecretChatDirection
	packet        *core.SecretChat
	chatID        int32
	accessHash    int64
	adminID       int64
	participantID int64
	group         core.DHGroup
	exponent      *big.Int
	inSeq         int32
	outSeq        int32
	peerLayer     int32
	ttl           *TTLManager
	rng           io.Reader
}

func RequestChat(ctx context.Context, invoker Invoker, user tl.Dynamic, rng io.Reader) (*Chat, error) {
	if invoker == nil || user.Name == "" {
		return nil, ErrSecret
	}
	if rng == nil {
		rng = rand.Reader
	}
	group, serverRandom, err := requestDHConfig(ctx, invoker)
	if err != nil {
		return nil, err
	}
	exponent, public, err := group.Generate(rng)
	if err != nil {
		return nil, err
	}
	if err := group.MixServerRandom(exponent, serverRandom); err != nil {
		return nil, err
	}
	public = dhRegenerate(group, exponent, rng)
	var random [4]byte
	if _, err := io.ReadFull(rng, random[:]); err != nil {
		return nil, err
	}
	randomID := int64(int32(binary.LittleEndian.Uint32(random[:])))
	result, err := invoker.Call(ctx, tl.Dynamic{
		Name: mask.MessagesRequestEncryption.String(),
		Fields: map[string]any{
			"user_id":   user,
			"random_id": int32(randomID),
			"g_a":       public,
		},
	})
	if err != nil {
		return nil, err
	}
	chat := &Chat{
		invoker:   invoker,
		state:     StateWaiting,
		direction: core.SecretChatFromOriginator,
		group:     group,
		exponent:  exponent,
		ttl:       NewTTLManager(nil),
		rng:       rng,
	}
	if err := chat.absorbEncryptedChat(result); err != nil {
		return nil, err
	}
	return chat, nil
}

func dhRegenerate(group core.DHGroup, exponent *big.Int, rng io.Reader) []byte {
	public := new(big.Int).Exp(group.G, exponent, group.P)
	return core.DHPad(public.Bytes())
}

func AcceptChat(ctx context.Context, invoker Invoker, requested tl.Dynamic, rng io.Reader) (*Chat, error) {
	if invoker == nil || requested.Name != mask.EncryptedChatRequested.String() {
		return nil, ErrSecret
	}
	if rng == nil {
		rng = rand.Reader
	}
	group, serverRandom, err := requestDHConfig(ctx, invoker)
	if err != nil {
		return nil, err
	}
	gA := fieldBytes(requested, "g_a")
	peer, err := group.ValidatePeer(gA)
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
	gB = dhRegenerate(group, exponent, rng)
	shared, err := group.Shared(peer, exponent)
	if err != nil {
		return nil, err
	}
	packet, err := core.NewSecretChat(shared)
	if err != nil {
		return nil, err
	}
	clear(shared)
	fingerprint := packet.KeyFingerprint()
	fingerprintLong := int64(binary.LittleEndian.Uint64(fingerprint[:]))
	chat := &Chat{
		invoker:       invoker,
		state:         StateRequested,
		direction:     core.SecretChatToOriginator,
		packet:        packet,
		chatID:        fieldInt32(requested, "id"),
		accessHash:    fieldInt64(requested, "access_hash"),
		adminID:       fieldInt64(requested, "admin_id"),
		participantID: fieldInt64(requested, "participant_id"),
		group:         group,
		ttl:           NewTTLManager(nil),
		rng:           rng,
	}
	result, err := invoker.Call(ctx, tl.Dynamic{
		Name: mask.MessagesAcceptEncryption.String(),
		Fields: map[string]any{
			"peer":            chat.inputPeer(),
			"g_b":             gB,
			"key_fingerprint": fingerprintLong,
		},
	})
	if err != nil {
		packet.Destroy()
		return nil, err
	}
	if err := chat.absorbEncryptedChat(result); err != nil {
		packet.Destroy()
		return nil, err
	}
	expected := packet.KeyFingerprint()
	if got := fieldInt64(result, "key_fingerprint"); got != int64(binary.LittleEndian.Uint64(expected[:])) {
		packet.Destroy()
		return nil, fmt.Errorf("%w: key fingerprint mismatch", ErrSecret)
	}
	chat.state = StateActive
	return chat, nil
}

func (x *Chat) CompleteExchange(gB []byte) error {
	if x == nil {
		return ErrSecret
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.state != StateWaiting || x.exponent == nil {
		return ErrSecret
	}
	shared, err := x.group.SharedFromBytes(gB, x.exponent.Bytes())
	if err != nil {
		return err
	}
	packet, err := core.NewSecretChat(shared)
	if err != nil {
		return err
	}
	clear(shared)
	x.packet = packet
	x.state = StateActive
	return nil
}

func (x *Chat) VerifyFingerprint(fingerprint [8]byte) error {
	if x == nil {
		return ErrSecret
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.packet == nil {
		return ErrSecret
	}
	if !core.DHFingerprintMatches(x.packet.KeyFingerprint(), fingerprint) {
		return fmt.Errorf("%w: key fingerprint", ErrSecret)
	}
	return nil
}

func (x *Chat) Fingerprint() ([8]byte, error) {
	if x == nil {
		return [8]byte{}, ErrSecret
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.packet == nil {
		return [8]byte{}, ErrSecret
	}
	return x.packet.KeyFingerprint(), nil
}

func (x *Chat) Visualization() ([36]byte, error) {
	if x == nil {
		return [36]byte{}, ErrSecret
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.packet == nil {
		return [36]byte{}, ErrSecret
	}
	return x.packet.ActiveVisualization()
}

func (x *Chat) State() State {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.state
}

func (x *Chat) TTL() *TTLManager {
	return x.ttl
}

func (x *Chat) PeerLayer() int32 {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.peerLayer
}

func (x *Chat) ChatID() int32 {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.chatID
}

func (x *Chat) SendMessage(ctx context.Context, text string, ttl int32) (int64, error) {
	if x == nil || ttl < 0 || (ttl > 0 && x.ttl == nil) {
		return 0, ErrSecret
	}
	randomID, err := x.randomID()
	if err != nil {
		return 0, err
	}
	inner := tl.Dynamic{
		Name: mask.DecryptedMessage.String(),
		Fields: map[string]any{
			"random_id": randomID,
			"ttl":       ttl,
			"message":   text,
		},
	}
	if ttl > 0 {
		x.ttl.trackFor(randomID, ttl)
	}
	if err := x.sendInner(ctx, inner, false, randomID); err != nil {
		if ttl > 0 {
			x.ttl.forgetUnread(randomID)
		}
		return 0, err
	}
	return randomID, nil
}

func (x *Chat) SendMedia(ctx context.Context, text string, media tl.Dynamic, ttl int32) (int64, error) {
	if x == nil || ttl < 0 || (ttl > 0 && x.ttl == nil) {
		return 0, ErrSecret
	}
	randomID, err := x.randomID()
	if err != nil {
		return 0, err
	}
	inner := tl.Dynamic{
		Name: mask.DecryptedMessage.String(),
		Fields: map[string]any{
			"random_id": randomID,
			"ttl":       ttl,
			"message":   text,
			"media":     media,
		},
	}
	if ttl > 0 {
		x.ttl.trackFor(randomID, ttl)
	}
	if err := x.sendInner(ctx, inner, false, randomID); err != nil {
		if ttl > 0 {
			x.ttl.forgetUnread(randomID)
		}
		return 0, err
	}
	return randomID, nil
}

func (x *Chat) SendService(ctx context.Context, action tl.Dynamic, ttl int32) (int64, error) {
	if x == nil || ttl != 0 {
		return 0, ErrSecret
	}
	randomID, err := x.randomID()
	if err != nil {
		return 0, err
	}
	inner := tl.Dynamic{
		Name: mask.DecryptedMessageService.String(),
		Fields: map[string]any{
			"random_id": randomID,
			"action":    action,
		},
	}
	if err := x.sendInner(ctx, inner, true, randomID); err != nil {
		return 0, err
	}
	return randomID, nil
}

func (x *Chat) NotifyLayer(ctx context.Context) error {
	_, err := x.SendService(ctx, tl.Dynamic{
		Name:   mask.DecryptedMessageActionNotifyLayer.String(),
		Fields: map[string]any{"layer": int32(SecretLayer)},
	}, 0)
	return err
}

func (x *Chat) SetMessageTTL(ctx context.Context, seconds int32) error {
	if x == nil || seconds < 0 {
		return ErrSecret
	}
	_, err := x.SendService(ctx, tl.Dynamic{
		Name:   mask.DecryptedMessageActionSetMessageTTL.String(),
		Fields: map[string]any{"ttl_seconds": seconds},
	}, 0)
	if err == nil {
		x.ttl.SetDuration(seconds)
	}
	return err
}

func (x *Chat) MarkRead(ctx context.Context, randomIDs ...int64) error {
	if len(randomIDs) == 0 {
		return ErrSecret
	}
	ids := make([]any, len(randomIDs))
	for index, randomID := range randomIDs {
		ids[index] = randomID
	}
	_, err := x.SendService(ctx, tl.Dynamic{
		Name:   mask.DecryptedMessageActionReadMessages.String(),
		Fields: map[string]any{"random_ids": ids},
	}, 0)
	if err == nil {
		x.ttl.MarkRead(randomIDs...)
	}
	return err
}

func (x *Chat) HandleMessage(data []byte) (Decoded, error) {
	if x == nil {
		return Decoded{}, ErrSecret
	}
	x.mu.Lock()
	if x.packet == nil || x.state != StateActive {
		x.mu.Unlock()
		return Decoded{}, ErrSecret
	}
	packet := x.packet
	direction := oppositeDirection(x.direction)
	x.mu.Unlock()
	outer, err := OpenMessage(packet, direction, data)
	if err != nil {
		return Decoded{}, err
	}
	inner, inSeq, outSeq, err := UnwrapLayer(outer)
	if err != nil {
		return Decoded{}, err
	}
	decoded := Decoded{InSeq: inSeq, OutSeq: outSeq}
	switch inner.Name {
	case mask.DecryptedMessage.String(), mask.DecryptedMessage46.String(), mask.DecryptedMessage23.String(), mask.DecryptedMessage8.String():
		decoded.RandomID = fieldInt64(inner, "random_id")
		decoded.Text = fieldString(inner, "message")
		decoded.TTL = fieldInt32(inner, "ttl")
		if media, ok := inner.Fields["media"].(tl.Dynamic); ok {
			decoded.Media = media
		}
		if decoded.TTL > 0 {
			x.ttl.trackFor(decoded.RandomID, decoded.TTL)
		}
	case mask.DecryptedMessageService.String(), mask.DecryptedMessageService8.String():
		decoded.RandomID = fieldInt64(inner, "random_id")
		action, ok := inner.Fields["action"].(tl.Dynamic)
		if !ok {
			return Decoded{}, ErrSecret
		}
		decoded.Action = action
		if err := x.handleAction(action); err != nil {
			return Decoded{}, err
		}
	default:
		return Decoded{}, fmt.Errorf("%w: %s", ErrSecret, inner.Name)
	}
	return decoded, nil
}

func (x *Chat) handleAction(action tl.Dynamic) error {
	switch action.Name {
	case mask.DecryptedMessageActionSetMessageTTL.String():
		x.ttl.SetDuration(fieldInt32(action, "ttl_seconds"))
	case mask.DecryptedMessageActionReadMessages.String():
		x.ttl.MarkRead(int64Slice(action, "random_ids")...)
	case mask.DecryptedMessageActionDeleteMessages.String():
		x.ttl.Remove(int64Slice(action, "random_ids")...)
	case mask.DecryptedMessageActionFlushHistory.String():
		x.ttl.Flush()
	case mask.DecryptedMessageActionNotifyLayer.String():
		x.mu.Lock()
		x.peerLayer = fieldInt32(action, "layer")
		x.mu.Unlock()
	}
	return nil
}

func (x *Chat) sendInner(ctx context.Context, inner tl.Dynamic, service bool, randomID int64) error {
	if x == nil {
		return ErrSecret
	}
	x.mu.Lock()
	if x.packet == nil || x.state != StateActive {
		x.mu.Unlock()
		return ErrSecret
	}
	packet := x.packet
	direction := x.direction
	x.outSeq++
	outer, err := WrapLayer(inner, x.inSeq, x.outSeq, x.rng)
	x.mu.Unlock()
	if err != nil {
		return err
	}
	data, err := SealMessage(packet, direction, outer, x.rng)
	if err != nil {
		return err
	}
	name := mask.MessagesSendEncrypted.String()
	fields := map[string]any{
		"peer":      x.inputPeer(),
		"random_id": randomID,
		"data":      data,
	}
	if service {
		name = mask.MessagesSendEncryptedService.String()
	}
	request := tl.Dynamic{Name: name, Fields: fields}
	_, err = x.invoker.Call(ctx, request)
	return err
}

func (x *Chat) inputPeer() tl.Dynamic {
	x.mu.Lock()
	defer x.mu.Unlock()
	return tl.Dynamic{
		Name: mask.InputEncryptedChat.String(),
		Fields: map[string]any{
			"chat_id":     x.chatID,
			"access_hash": x.accessHash,
		},
	}
}

func (x *Chat) randomID() (int64, error) {
	x.mu.Lock()
	rng := x.rng
	x.mu.Unlock()
	if rng == nil {
		rng = rand.Reader
	}
	var raw [8]byte
	if _, err := io.ReadFull(rng, raw[:]); err != nil {
		return 0, err
	}
	return int64(binary.LittleEndian.Uint64(raw[:])), nil
}

func (x *Chat) absorbEncryptedChat(value tl.Dynamic) error {
	switch value.Name {
	case mask.EncryptedChat.String(), mask.EncryptedChatWaiting.String(), mask.EncryptedChatRequested.String():
		x.mu.Lock()
		if x.chatID == 0 {
			x.chatID = fieldInt32(value, "id")
			x.accessHash = fieldInt64(value, "access_hash")
			x.adminID = fieldInt64(value, "admin_id")
			x.participantID = fieldInt64(value, "participant_id")
		}
		x.mu.Unlock()
		return nil
	case mask.EncryptedChatDiscarded.String():
		x.mu.Lock()
		x.state = StateDiscarded
		x.mu.Unlock()
		return ErrSecret
	}
	return fmt.Errorf("%w: %s", ErrSecret, value.Name)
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
		return core.DHGroup{}, nil, ErrSecret
	}
	p := fieldBytes(result, "p")
	g := int(fieldInt32(result, "g"))
	group, err := core.DHGroupFrom(g, p)
	if err != nil {
		return core.DHGroup{}, nil, err
	}
	if err := group.Validate(); err != nil {
		return core.DHGroup{}, nil, err
	}
	return group, fieldBytes(result, "random"), nil
}

func oppositeDirection(direction core.SecretChatDirection) core.SecretChatDirection {
	if direction == core.SecretChatFromOriginator {
		return core.SecretChatToOriginator
	}
	return core.SecretChatFromOriginator
}

func int64Slice(value tl.Dynamic, name string) []int64 {
	switch raw := value.Fields[name].(type) {
	case []int64:
		return raw
	case []any:
		out := make([]int64, 0, len(raw))
		for _, item := range raw {
			if number, ok := item.(int64); ok {
				out = append(out, number)
			}
		}
		return out
	}
	return nil
}

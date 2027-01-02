package calls

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"github.com/i-execute/GTG/internal/mask"
	"io"
	"sync"

	"github.com/i-execute/GTG/tl"
)

var ErrGroupCallUnresolved = errors.New("gtg: group call creation returned no unique handle")

type GroupCall struct {
	mu         sync.Mutex
	invoker    Invoker
	callID     int64
	accessHash int64
	title      string
	rtmp       bool
	rng        io.Reader
}

func CreateGroupCall(ctx context.Context, invoker Invoker, peer tl.Dynamic, title string, rtmpStream bool, rng io.Reader) (*GroupCall, tl.Dynamic, error) {
	if invoker == nil || peer.Name == "" {
		return nil, tl.Dynamic{}, ErrCall
	}
	if rng == nil {
		rng = rand.Reader
	}
	var random [4]byte
	if _, err := io.ReadFull(rng, random[:]); err != nil {
		return nil, tl.Dynamic{}, err
	}
	flags := int32(0)
	fields := map[string]any{
		"peer":      peer,
		"random_id": int32(binary.LittleEndian.Uint32(random[:])),
	}
	if title != "" {
		flags |= 1
		fields["title"] = title
	}
	if rtmpStream {
		flags |= 4
		fields["rtmp_stream"] = true
	}
	fields["flags"] = flags
	result, err := invoker.Call(ctx, tl.Dynamic{Name: mask.PhoneCreateGroupCall.String(), Fields: fields})
	if err != nil {
		return nil, tl.Dynamic{}, err
	}
	group := &GroupCall{invoker: invoker, title: title, rtmp: rtmpStream, rng: rng}
	group.absorbUpdates(result)
	if group.CallID() == 0 {
		return nil, result, ErrGroupCallUnresolved
	}
	return group, result, nil
}

func (x *GroupCall) Join(ctx context.Context, joinAs tl.Dynamic, params map[string]any, muted, videoStopped bool) (tl.Dynamic, error) {
	payload, err := json.Marshal(params)
	if err != nil {
		return tl.Dynamic{}, err
	}
	flags := int32(0)
	fields := map[string]any{
		"call":    x.inputCall(),
		"join_as": joinAs,
		"params":  tl.Dynamic{Name: mask.DataJSON.String(), Fields: map[string]any{"data": string(payload)}},
	}
	if muted {
		flags |= 1
		fields["muted"] = true
	}
	if videoStopped {
		flags |= 4
		fields["video_stopped"] = true
	}
	fields["flags"] = flags
	result, err := x.invoker.Call(ctx, tl.Dynamic{Name: mask.PhoneJoinGroupCall.String(), Fields: fields})
	if err != nil {
		return tl.Dynamic{}, err
	}
	x.absorbUpdates(result)
	return result, nil
}

func (x *GroupCall) JoinPresentation(ctx context.Context, params map[string]any) (tl.Dynamic, error) {
	payload, err := json.Marshal(params)
	if err != nil {
		return tl.Dynamic{}, err
	}
	return x.invoker.Call(ctx, tl.Dynamic{
		Name: mask.PhoneJoinGroupCallPresentation.String(),
		Fields: map[string]any{
			"call":   x.inputCall(),
			"params": tl.Dynamic{Name: mask.DataJSON.String(), Fields: map[string]any{"data": string(payload)}},
		},
	})
}

func (x *GroupCall) Leave(ctx context.Context, source int32) (tl.Dynamic, error) {
	return x.invoker.Call(ctx, tl.Dynamic{
		Name:   mask.PhoneLeaveGroupCall.String(),
		Fields: map[string]any{"call": x.inputCall(), "source": source},
	})
}

func (x *GroupCall) Invite(ctx context.Context, users []any) (tl.Dynamic, error) {
	return x.invoker.Call(ctx, tl.Dynamic{
		Name:   mask.PhoneInviteToGroupCall.String(),
		Fields: map[string]any{"call": x.inputCall(), "users": users},
	})
}

func (x *GroupCall) Discard(ctx context.Context) (tl.Dynamic, error) {
	result, err := x.invoker.Call(ctx, tl.Dynamic{
		Name:   mask.PhoneDiscardGroupCall.String(),
		Fields: map[string]any{"call": x.inputCall()},
	})
	if err == nil {
		x.absorbUpdates(result)
	}
	return result, err
}

func (x *GroupCall) Get(ctx context.Context, limit int32) (tl.Dynamic, error) {
	result, err := x.invoker.Call(ctx, tl.Dynamic{
		Name:   mask.PhoneGetGroupCall.String(),
		Fields: map[string]any{"call": x.inputCall(), "limit": limit},
	})
	if err != nil {
		return tl.Dynamic{}, err
	}
	x.absorbUpdates(result)
	return result, nil
}

func (x *GroupCall) Participants(ctx context.Context, ids []any, sources []any, offset string, limit int32) (tl.Dynamic, error) {
	return x.invoker.Call(ctx, tl.Dynamic{
		Name: mask.PhoneGetGroupParticipants.String(),
		Fields: map[string]any{
			"call":    x.inputCall(),
			"ids":     ids,
			"sources": sources,
			"offset":  offset,
			"limit":   limit,
		},
	})
}

func (x *GroupCall) CheckSources(ctx context.Context, sources []any) (tl.Dynamic, error) {
	return x.invoker.Call(ctx, tl.Dynamic{
		Name:   mask.PhoneCheckGroupCall.String(),
		Fields: map[string]any{"call": x.inputCall(), "sources": sources},
	})
}

type ParticipantEdit struct {
	Muted              *bool
	Volume             *int32
	RaiseHand          *bool
	VideoStopped       *bool
	VideoPaused        *bool
	PresentationPaused *bool
}

func (x *GroupCall) EditParticipant(ctx context.Context, participant tl.Dynamic, muted bool, volume int32, raiseHand, videoStopped bool) (tl.Dynamic, error) {
	var opts ParticipantEdit
	if muted {
		opts.Muted = &muted
	}
	if volume > 0 {
		opts.Volume = &volume
	}
	if raiseHand {
		opts.RaiseHand = &raiseHand
	}
	if videoStopped {
		opts.VideoStopped = &videoStopped
	}
	return x.EditParticipantWithOptions(ctx, participant, opts)
}

func (x *GroupCall) EditParticipantWithOptions(ctx context.Context, participant tl.Dynamic, opts ParticipantEdit) (tl.Dynamic, error) {
	fields := map[string]any{"call": x.inputCall(), "participant": participant}
	if opts.Volume != nil {
		fields["volume"] = *opts.Volume
	}
	for _, field := range []struct {
		name  string
		value *bool
	}{{"muted", opts.Muted}, {"raise_hand", opts.RaiseHand}, {"video_stopped", opts.VideoStopped}, {"video_paused", opts.VideoPaused}, {"presentation_paused", opts.PresentationPaused}} {
		if field.value != nil {
			fields[field.name] = boxedBool(*field.value)
		}
	}
	return x.invoker.Call(ctx, tl.Dynamic{Name: mask.PhoneEditGroupCallParticipant.String(), Fields: fields})
}

func boxedBool(value bool) tl.Dynamic {
	if value {
		return tl.Dynamic{Name: "boolTrue"}
	}
	return tl.Dynamic{Name: "boolFalse"}
}

func (x *GroupCall) EditTitle(ctx context.Context, title string) (tl.Dynamic, error) {
	x.mu.Lock()
	x.title = title
	x.mu.Unlock()
	return x.invoker.Call(ctx, tl.Dynamic{
		Name:   mask.PhoneEditGroupCallTitle.String(),
		Fields: map[string]any{"call": x.inputCall(), "title": title},
	})
}

func (x *GroupCall) JoinAsPeers(ctx context.Context, peer tl.Dynamic) (tl.Dynamic, error) {
	return x.invoker.Call(ctx, tl.Dynamic{
		Name:   mask.PhoneGetGroupCallJoinAs.String(),
		Fields: map[string]any{"peer": peer},
	})
}

func (x *GroupCall) ExportInvite(ctx context.Context, canSelfUnmute bool) (tl.Dynamic, error) {
	flags := int32(0)
	fields := map[string]any{"call": x.inputCall()}
	if canSelfUnmute {
		flags |= 1
		fields["can_self_unmute"] = true
	}
	fields["flags"] = flags
	return x.invoker.Call(ctx, tl.Dynamic{Name: mask.PhoneExportGroupCallInvite.String(), Fields: fields})
}

func (x *GroupCall) StartScheduled(ctx context.Context) (tl.Dynamic, error) {
	return x.invoker.Call(ctx, tl.Dynamic{
		Name:   mask.PhoneStartScheduledGroupCall.String(),
		Fields: map[string]any{"call": x.inputCall()},
	})
}

func (x *GroupCall) ToggleSettings(ctx context.Context, joinMuted *bool, messagesEnabled *bool) (tl.Dynamic, error) {
	flags := int32(0)
	fields := map[string]any{"call": x.inputCall()}
	if joinMuted != nil {
		flags |= 1
		fields["join_muted"] = boxedBool(*joinMuted)
	}
	if messagesEnabled != nil {
		flags |= 4
		fields["messages_enabled"] = boxedBool(*messagesEnabled)
	}
	fields["flags"] = flags
	return x.invoker.Call(ctx, tl.Dynamic{Name: mask.PhoneToggleGroupCallSettings.String(), Fields: fields})
}

func (x *GroupCall) StreamChannels(ctx context.Context) (tl.Dynamic, error) {
	return x.invoker.Call(ctx, tl.Dynamic{
		Name:   mask.PhoneGetGroupCallStreamChannels.String(),
		Fields: map[string]any{"call": x.inputCall()},
	})
}

func StreamRtmpURL(ctx context.Context, invoker Invoker, peer tl.Dynamic, revoke, liveStory bool) (tl.Dynamic, error) {
	if invoker == nil {
		return tl.Dynamic{}, ErrCall
	}
	flags := int32(0)
	fields := map[string]any{"peer": peer, "revoke": boxedBool(revoke)}
	if liveStory {
		flags |= 1
		fields["live_story"] = true
	}
	fields["flags"] = flags
	return invoker.Call(ctx, tl.Dynamic{Name: mask.PhoneGetGroupCallStreamRtmpUrl.String(), Fields: fields})
}

func (x *GroupCall) CallID() int64 {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.callID
}

func (x *GroupCall) inputCall() tl.Dynamic {
	x.mu.Lock()
	defer x.mu.Unlock()
	return tl.Dynamic{
		Name: mask.InputGroupCall.String(),
		Fields: map[string]any{
			"id":          x.callID,
			"access_hash": x.accessHash,
		},
	}
}

func (x *GroupCall) absorbUpdates(value tl.Dynamic) {
	var updates []any
	switch value.Name {
	case "updates", "updatesCombined":
		updates, _ = value.Fields["updates"].([]any)
	case "updateShort":
		updates = []any{value.Fields["update"]}
	case "phone.groupCall":
		updates = []any{tl.Dynamic{Name: mask.UpdateGroupCall.String(), Fields: map[string]any{"call": value.Fields["call"]}}}
	default:
		return
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	var candidate tl.Dynamic
	var id, hash int64
	for _, item := range updates {
		update, ok := item.(tl.Dynamic)
		if !ok || update.Name != mask.UpdateGroupCall.String() {
			continue
		}
		call, ok := update.Fields["call"].(tl.Dynamic)
		if !ok || call.Name != "groupCall" {
			continue
		}
		currentID, ok := call.Fields["id"].(int64)
		currentHash, hasHash := call.Fields["access_hash"].(int64)
		if !ok || currentID == 0 || !hasHash || (x.callID != 0 && x.callID != currentID) {
			continue
		}
		if id != 0 && id != currentID {
			return
		}
		candidate, id, hash = call, currentID, currentHash
	}
	if id != 0 {
		x.callID = id
		x.accessHash = hash
		if title, ok := candidate.Fields["title"].(string); ok {
			x.title = title
		}
	}
}

func fieldString(value tl.Dynamic, name string) string {
	raw, _ := value.Fields[name].(string)
	return raw
}

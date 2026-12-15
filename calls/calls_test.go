package calls

import (
	"bytes"
	"context"
	"crypto/rand"
	"math/big"
	"testing"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/tl"
)

type callRelay struct {
	group     core.DHGroup
	random    []byte
	gA        []byte
	gB        []byte
	gAHash    []byte
	finger    int64
	callID    int64
	access    int64
	requests  []string
	signaling [][]byte
}

type callSide struct {
	relay *callRelay
}

func (c *callSide) Call(ctx context.Context, request tl.Dynamic) (tl.Dynamic, error) {
	c.relay.requests = append(c.relay.requests, request.Name)
	switch request.Name {
	case "messages.getDhConfig":
		return tl.Dynamic{
			Name: "messages.dhConfig",
			Fields: map[string]any{
				"g":       int32(c.relay.group.G.Int64()),
				"p":       c.relay.group.P.Bytes(),
				"version": int32(1),
				"random":  c.relay.random,
			},
		}, nil
	case "phone.requestCall":
		c.relay.gAHash, _ = request.Fields["g_a_hash"].([]byte)
		c.relay.callID = 77
		c.relay.access = 555
		protocol, _ := request.Fields["protocol"].(tl.Dynamic)
		return phoneWrap(tl.Dynamic{
			Name: "phoneCallRequested",
			Fields: map[string]any{
				"flags":          int32(0),
				"video":          request.Fields["video"],
				"id":             int64(77),
				"access_hash":    int64(555),
				"date":           int32(1),
				"admin_id":       int64(1),
				"participant_id": int64(2),
				"g_a_hash":       c.relay.gAHash,
				"protocol":       protocol,
			},
		}), nil
	case "phone.acceptCall":
		c.relay.gB, _ = request.Fields["g_b"].([]byte)
		protocol := DefaultProtocol().dynamic()
		return phoneWrap(tl.Dynamic{
			Name: "phoneCall",
			Fields: map[string]any{
				"flags":           int32(0),
				"id":              int64(77),
				"access_hash":     int64(555),
				"date":            int32(1),
				"admin_id":        int64(1),
				"participant_id":  int64(2),
				"g_a_or_b":        c.relay.gB,
				"key_fingerprint": int64(0),
				"protocol":        protocol,
				"connections":     []any{},
				"start_date":      int32(2),
			},
		}), nil
	case "phone.confirmCall":
		c.relay.gA, _ = request.Fields["g_a"].([]byte)
		c.relay.finger = request.Fields["key_fingerprint"].(int64)
		protocol := DefaultProtocol().dynamic()
		return phoneWrap(tl.Dynamic{
			Name: "phoneCall",
			Fields: map[string]any{
				"flags":           int32(0),
				"id":              int64(77),
				"access_hash":     int64(555),
				"date":            int32(1),
				"admin_id":        int64(1),
				"participant_id":  int64(2),
				"g_a_or_b":        c.relay.gB,
				"key_fingerprint": c.relay.finger,
				"protocol":        protocol,
				"connections":     []any{},
				"start_date":      int32(2),
			},
		}), nil
	case "phone.sendSignalingData":
		data, _ := request.Fields["data"].([]byte)
		c.relay.signaling = append(c.relay.signaling, data)
		return tl.Dynamic{Name: "boolTrue", Fields: map[string]any{}}, nil
	case "phone.receivedCall":
		return tl.Dynamic{Name: "boolTrue", Fields: map[string]any{}}, nil
	case "phone.discardCall":
		return tl.Dynamic{Name: "updates", Fields: map[string]any{"updates": []any{}, "users": []any{}, "chats": []any{}, "date": int32(3)}}, nil
	case "phone.createGroupCall", "phone.joinGroupCall", "phone.leaveGroupCall", "phone.discardGroupCall", "phone.inviteToGroupCall", "phone.editGroupCallTitle", "phone.editGroupCallParticipant", "phone.toggleGroupCallSettings", "phone.startScheduledGroupCall", "phone.joinGroupCallPresentation":
		return groupUpdates(900, 4321), nil
	case "phone.getGroupCall":
		return tl.Dynamic{
			Name: "phone.groupCall",
			Fields: map[string]any{
				"call":                     tl.Dynamic{Name: "groupCall", Fields: map[string]any{"flags": int32(0), "id": int64(900), "access_hash": int64(4321), "participants_count": int32(3), "unmuted_video_limit": int32(0), "version": int32(1)}},
				"participants":             []any{},
				"participants_next_offset": "",
				"chats":                    []any{},
				"users":                    []any{},
			},
		}, nil
	case "phone.getGroupParticipants":
		return tl.Dynamic{
			Name: "phone.groupParticipants",
			Fields: map[string]any{
				"count":        int32(3),
				"participants": []any{},
				"next_offset":  "",
				"chats":        []any{},
				"users":        []any{},
				"version":      int32(1),
			},
		}, nil
	case "phone.checkGroupCall":
		return tl.Dynamic{Name: "vector", Fields: map[string]any{}}, nil
	case "phone.getGroupCallJoinAs":
		return tl.Dynamic{Name: "phone.joinAsPeers", Fields: map[string]any{"peers": []any{}, "chats": []any{}, "users": []any{}}}, nil
	case "phone.exportGroupCallInvite":
		return tl.Dynamic{Name: "phone.exportedGroupCallInvite", Fields: map[string]any{"link": "https://t.me/joinchat/test"}}, nil
	case "phone.getGroupCallStreamChannels":
		channel := tl.Dynamic{Name: "groupCallStreamChannel", Fields: map[string]any{"channel": int32(1), "scale": int32(10000), "last_timestamp_ms": int64(5)}}
		return tl.Dynamic{Name: "phone.groupCallStreamChannels", Fields: map[string]any{"channels": []any{channel}}}, nil
	case "phone.getGroupCallStreamRtmpUrl":
		return tl.Dynamic{Name: "phone.groupCallStreamRtmpUrl", Fields: map[string]any{"url": "rtmps://live.example/app", "key": "streamkey"}}, nil
	}
	return tl.Dynamic{}, nil
}

func phoneWrap(inner tl.Dynamic) tl.Dynamic {
	return tl.Dynamic{Name: "phone.phoneCall", Fields: map[string]any{"phone_call": inner, "users": []any{}}}
}

func groupUpdates(id, access int64) tl.Dynamic {
	call := tl.Dynamic{Name: "groupCall", Fields: map[string]any{"flags": int32(0), "id": id, "access_hash": access, "participants_count": int32(1), "unmuted_video_limit": int32(0), "version": int32(1)}}
	update := tl.Dynamic{Name: "updateGroupCall", Fields: map[string]any{"call": call}}
	return tl.Dynamic{Name: "updates", Fields: map[string]any{"updates": []any{update}, "users": []any{}, "chats": []any{}, "date": int32(3)}}
}

func newCallRelay(t *testing.T) (*callRelay, *callSide) {
	t.Helper()
	relay := &callRelay{group: core.KnownDHGroup()}
	relay.random = make([]byte, 256)
	if _, err := rand.Read(relay.random); err != nil {
		t.Fatal(err)
	}
	return relay, &callSide{relay: relay}
}

func callPair(t *testing.T) (*callRelay, *Call, *Call) {
	t.Helper()
	ctx := context.Background()
	relay, side := newCallRelay(t)
	user := tl.Dynamic{Name: "inputUser", Fields: map[string]any{"user_id": int64(2), "access_hash": int64(9)}}
	callA, err := RequestCall(ctx, side, user, false, DefaultProtocol(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	requested := tl.Dynamic{
		Name: "phoneCallRequested",
		Fields: map[string]any{
			"flags":          int32(0),
			"id":             int64(77),
			"access_hash":    int64(555),
			"date":           int32(1),
			"admin_id":       int64(1),
			"participant_id": int64(2),
			"g_a_hash":       relay.gAHash,
			"protocol":       DefaultProtocol().dynamic(),
		},
	}
	callB, err := AcceptCall(ctx, side, requested, DefaultProtocol(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := callA.OnAccepted(relay.gB); err != nil {
		t.Fatal(err)
	}
	if err := callA.Confirm(ctx); err != nil {
		t.Fatal(err)
	}
	if err := callB.OnConfirmed(relay.gA, relay.finger); err != nil {
		t.Fatal(err)
	}
	return relay, callA, callB
}

func TestCallSetupRoundTrip(t *testing.T) {
	_, callA, callB := callPair(t)
	if callA.State() != StateActive || callB.State() != StateActive {
		t.Fatalf("states %d %d", callA.State(), callB.State())
	}
	keyA, err := callA.AuthKey()
	if err != nil {
		t.Fatal(err)
	}
	keyB, err := callB.AuthKey()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(keyA, keyB) {
		t.Fatal("auth keys diverge")
	}
	fingerA, _ := callA.Fingerprint()
	fingerB, _ := callB.Fingerprint()
	if !core.DHFingerprintMatches(fingerA, fingerB) {
		t.Fatal("fingerprints diverge")
	}
	if callA.CallID() != 77 || callB.CallID() != 77 {
		t.Fatalf("call ids %d %d", callA.CallID(), callB.CallID())
	}
	t.Logf("call-setup: request->accept->confirm, shared key %d bytes, fingerprint aligned", len(keyA))
}

func TestCallRejectsTamperedGAHash(t *testing.T) {
	relay, callA, callB := callPair(t)
	_ = callA
	other := make([]byte, len(relay.gA))
	copy(other, relay.gA)
	other[0] ^= 0xff
	if err := callB.OnConfirmed(other, relay.finger); err == nil {
		t.Fatal("tampered g_a accepted")
	}
	ctx := context.Background()
	relay2, side2 := newCallRelay(t)
	user := tl.Dynamic{Name: "inputUser", Fields: map[string]any{"user_id": int64(2), "access_hash": int64(9)}}
	if _, err := RequestCall(ctx, side2, user, false, DefaultProtocol(), rand.Reader); err != nil {
		t.Fatal(err)
	}
	composite := new(big.Int).Sub(core.KnownDHGroup().P, big.NewInt(2)).Bytes()
	relay2.group = core.DHGroup{G: big.NewInt(3), P: new(big.Int).SetBytes(composite)}
	requested := tl.Dynamic{
		Name: "phoneCallRequested",
		Fields: map[string]any{
			"id": int64(1), "access_hash": int64(1), "date": int32(1),
			"admin_id": int64(1), "participant_id": int64(2),
			"g_a_hash": relay2.gAHash,
			"protocol": DefaultProtocol().dynamic(),
		},
	}
	if _, err := AcceptCall(ctx, side2, requested, DefaultProtocol(), rand.Reader); err == nil {
		t.Fatal("composite p accepted for call")
	}
	t.Logf("call-tamper: wrong g_a hash and composite p rejected")
}

func TestCallSignalingExchange(t *testing.T) {
	relay, callA, callB := callPair(t)
	ctx := context.Background()
	if err := callA.SendSignalingData(ctx, []byte{0x01, 0x02, 0x03}); err != nil {
		t.Fatal(err)
	}
	if err := callB.SendSignalingData(ctx, []byte{0xaa}); err != nil {
		t.Fatal(err)
	}
	if len(relay.signaling) != 2 {
		t.Fatalf("signaling count %d", len(relay.signaling))
	}
	got := callB.OnSignalingData(relay.signaling[0])
	if !bytes.Equal(got, []byte{0x01, 0x02, 0x03}) {
		t.Fatal("signaling payload")
	}
	if err := callB.Received(ctx); err != nil {
		t.Fatal(err)
	}
	t.Logf("call-signaling: %d payloads relayed, received-call ack sent", len(relay.signaling))
}

func TestCallDiscardFlow(t *testing.T) {
	relay, callA, callB := callPair(t)
	_ = callB
	ctx := context.Background()
	reason := tl.Dynamic{Name: "phoneCallDiscardReasonHangup", Fields: map[string]any{}}
	if err := callA.Discard(ctx, 15, reason, 42); err != nil {
		t.Fatal(err)
	}
	if callA.State() != StateDiscarded {
		t.Fatalf("state %d", callA.State())
	}
	if !containsName(relay.requests, "phone.discardCall") {
		t.Fatal("discard rpc missing")
	}
	missed := tl.Dynamic{Name: "phoneCallDiscardReasonMissed", Fields: map[string]any{}}
	if err := callB.Discard(ctx, 0, missed, 42); err != nil {
		t.Fatal(err)
	}
	t.Logf("call-discard: hangup and missed reasons delivered, states discarded")
}

func TestGroupCallFlow(t *testing.T) {
	_, side := newCallRelay(t)
	ctx := context.Background()
	peer := tl.Dynamic{Name: "inputPeerUser", Fields: map[string]any{"user_id": int64(2), "access_hash": int64(9)}}
	group, updates, err := CreateGroupCall(ctx, side, peer, "standup", false, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if group.CallID() != 900 {
		t.Fatalf("call id %d", group.CallID())
	}
	if updates.Name != "updates" {
		t.Fatalf("updates %s", updates.Name)
	}
	if _, err := group.Join(ctx, peer, map[string]any{"ufrag": "test", "pwd": "test"}, true, true); err != nil {
		t.Fatal(err)
	}
	if _, err := group.Participants(ctx, []any{peer}, []any{int32(1)}, "", 20); err != nil {
		t.Fatal(err)
	}
	if _, err := group.CheckSources(ctx, []any{int32(1)}); err != nil {
		t.Fatal(err)
	}
	if _, err := group.EditTitle(ctx, "standup v2"); err != nil {
		t.Fatal(err)
	}
	if _, err := group.Invite(ctx, []any{peer}); err != nil {
		t.Fatal(err)
	}
	if _, err := group.EditParticipant(ctx, peer, true, 100, false, true); err != nil {
		t.Fatal(err)
	}
	channels, err := group.StreamChannels(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if channels.Name != "phone.groupCallStreamChannels" {
		t.Fatalf("channels %s", channels.Name)
	}
	rtmp, err := StreamRtmpURL(ctx, side, peer, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if fieldString(rtmp, "url") == "" {
		t.Fatal("empty rtmp url")
	}
	if _, err := group.Leave(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := group.Discard(ctx); err != nil {
		t.Fatal(err)
	}
	t.Logf("group-call: create/join/participants/rtmp/leave ok, rtmp %s", fieldString(rtmp, "url"))
}

func TestProtocolParams(t *testing.T) {
	protocol := DefaultProtocol().dynamic()
	flags := protocol.Fields["flags"].(int32)
	if flags&1 == 0 || flags&2 == 0 {
		t.Fatalf("transport flags %d", flags)
	}
	versions, ok := protocol.Fields["library_versions"].([]any)
	if !ok || len(versions) == 0 {
		t.Fatal("library versions missing")
	}
	if protocol.Fields["max_layer"].(int32) <= protocol.Fields["min_layer"].(int32) {
		t.Fatal("layer range")
	}
	t.Logf("protocol: udp p2p+reflector, layers %v..%v, libs %v", protocol.Fields["min_layer"], protocol.Fields["max_layer"], versions)
}

func containsName(names []string, want string) bool {
	for _, name := range names {
		if name == want {
			return true
		}
	}
	return false
}

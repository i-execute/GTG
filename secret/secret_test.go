package secret

import (
	"bytes"
	"context"
	"crypto/rand"
	"math/big"
	"testing"
	"time"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/crypto"
	"github.com/i-execute/GTG/tl"
)

type manualClock struct {
	now time.Time
}

func (c *manualClock) Now() time.Time { return c.now }

type relayServer struct {
	group    core.DHGroup
	random   []byte
	gA       []byte
	chatID   int32
	access   int64
	finger   int64
	inboxA   [][]byte
	inboxB   [][]byte
	lastGB   []byte
	tamperP  []byte
	tamperGA bool
}

type relaySide struct {
	server *relayServer
	isA    bool
}

func (r *relaySide) Call(ctx context.Context, request tl.Dynamic) (tl.Dynamic, error) {
	switch request.Name {
	case "messages.getDhConfig":
		p := r.server.group.P.Bytes()
		if r.server.tamperP != nil {
			p = r.server.tamperP
		}
		return tl.Dynamic{
			Name: "messages.dhConfig",
			Fields: map[string]any{
				"g":       int32(r.server.group.G.Int64()),
				"p":       p,
				"version": int32(1),
				"random":  r.server.random,
			},
		}, nil
	case "messages.requestEncryption":
		gA, _ := request.Fields["g_a"].([]byte)
		r.server.gA = gA
		r.server.chatID = 17
		r.server.access = 4242
		return tl.Dynamic{
			Name: "encryptedChatWaiting",
			Fields: map[string]any{
				"id":             int32(17),
				"access_hash":    int64(4242),
				"date":           int32(1),
				"admin_id":       int64(1),
				"participant_id": int64(2),
			},
		}, nil
	case "messages.acceptEncryption":
		gB, _ := request.Fields["g_b"].([]byte)
		fingerprint := request.Fields["key_fingerprint"].(int64)
		r.server.finger = fingerprint
		r.server.lastGB = gB
		give := gB
		if r.server.tamperGA {
			give = r.server.gA
			bad := make([]byte, len(give))
			copy(bad, give)
			bad[len(bad)-1] ^= 0xff
			r.server.gA = bad
		}
		return tl.Dynamic{
			Name: "encryptedChat",
			Fields: map[string]any{
				"id":              int32(17),
				"access_hash":     int64(4242),
				"date":            int32(1),
				"admin_id":        int64(1),
				"participant_id":  int64(2),
				"g_a_or_b":        give,
				"key_fingerprint": fingerprint,
			},
		}, nil
	case "messages.sendEncrypted", "messages.sendEncryptedService":
		data, _ := request.Fields["data"].([]byte)
		if r.isA {
			r.server.inboxB = append(r.server.inboxB, data)
		} else {
			r.server.inboxA = append(r.server.inboxA, data)
		}
		return tl.Dynamic{Name: "messages.sentEncryptedMessage", Fields: map[string]any{"date": int32(1)}}, nil
	}
	return tl.Dynamic{}, nil
}

func newRelay(t *testing.T) (*relayServer, *relaySide, *relaySide) {
	t.Helper()
	server := &relayServer{group: core.KnownDHGroup()}
	server.random = make([]byte, 256)
	if _, err := rand.Read(server.random); err != nil {
		t.Fatal(err)
	}
	return server, &relaySide{server: server, isA: true}, &relaySide{server: server, isA: false}
}

func TestSecretChatRoundTrip(t *testing.T) {
	server, sideA, sideB := newRelay(t)
	ctx := context.Background()
	user := tl.Dynamic{Name: "inputUser", Fields: map[string]any{"user_id": int64(2), "access_hash": int64(9)}}
	chatA, err := RequestChat(ctx, sideA, user, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	requested := tl.Dynamic{
		Name: "encryptedChatRequested",
		Fields: map[string]any{
			"id":             int32(17),
			"access_hash":    int64(4242),
			"date":           int32(1),
			"admin_id":       int64(1),
			"participant_id": int64(2),
			"g_a":            server.gA,
		},
	}
	chatB, err := AcceptChat(ctx, sideB, requested, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if chatB.State() != StateActive {
		t.Fatalf("B state %d", chatB.State())
	}
	if err := chatA.CompleteExchange(server.lastGB); err != nil {
		t.Fatal(err)
	}
	fingerA, err := chatA.Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	fingerB, err := chatB.Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	if fingerA != fingerB {
		t.Fatal("fingerprints differ")
	}
	if err := chatA.VerifyFingerprint(fingerB); err != nil {
		t.Fatalf("fingerprint verify: %v", err)
	}
	if err := chatB.VerifyFingerprint(fingerA); err != nil {
		t.Fatal(err)
	}
	if err := chatA.NotifyLayer(ctx); err != nil {
		t.Fatal(err)
	}
	randomID, err := chatA.SendMessage(ctx, "hello secret", 0)
	if err != nil {
		t.Fatal(err)
	}
	if randomID == 0 {
		t.Fatal("zero random id")
	}
	if len(server.inboxB) != 2 {
		t.Fatalf("inbox B %d", len(server.inboxB))
	}
	decoded, err := chatB.HandleMessage(server.inboxB[1])
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Text != "hello secret" {
		t.Fatalf("text %q", decoded.Text)
	}
	if decoded.RandomID != randomID {
		t.Fatal("random id mismatch")
	}
	if err := chatB.NotifyLayer(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := chatA.HandleMessage(server.inboxA[0]); err != nil {
		t.Fatal(err)
	}
	idB, err := chatB.SendMessage(ctx, "reply back", 0)
	if err != nil {
		t.Fatal(err)
	}
	decodedA, err := chatA.HandleMessage(server.inboxA[1])
	if err != nil {
		t.Fatal(err)
	}
	if decodedA.Text != "reply back" || decodedA.RandomID != idB {
		t.Fatalf("reply mismatch %q", decodedA.Text)
	}
	if chatA.PeerLayer() != int32(SecretLayer) {
		t.Fatalf("peer layer %d", chatA.PeerLayer())
	}
	t.Logf("secret-roundtrip: handshake ok, fingerprint aligned, both directions delivered")
}

func TestSecretChatFileRoundTrip(t *testing.T) {
	server, sideA, sideB := newRelay(t)
	ctx := context.Background()
	chatA, chatB := handshakePair(t, ctx, server, sideA, sideB)
	key, iv, err := GenerateFileKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	plain := []byte("file payload bytes for secret chat")
	cipher, err := EncryptFile(key, iv, plain, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(cipher, plain) {
		t.Fatal("plaintext leaked")
	}
	media := FileMedia("note.bin", "application/octet-stream", int64(len(plain)), key, iv, "caption")
	if _, err := chatA.SendMedia(ctx, "", media, 0); err != nil {
		t.Fatal(err)
	}
	decoded, err := chatB.HandleMessage(server.inboxB[len(server.inboxB)-1])
	if err != nil {
		t.Fatal(err)
	}
	gotKey := fieldBytes(decoded.Media, "key")
	gotIV := fieldBytes(decoded.Media, "iv")
	restored, err := DecryptFile(gotKey, gotIV, cipher)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(restored, plain) {
		t.Fatal("file mismatch")
	}
	if FileFingerprint(key) == 0 {
		t.Log("file fingerprint zero (possible but unlikely)")
	}
	t.Logf("secret-file: %d bytes encrypted, media keys delivered, restored ok", len(plain))
}

func TestSecretChatTTLDeletesAfterRead(t *testing.T) {
	clock := &manualClock{now: time.Unix(1700000000, 0)}
	manager := NewTTLManager(clock)
	manager.SetDuration(60)
	manager.Track(1)
	manager.Track(2)
	manager.MarkRead(1)
	if expired := manager.Expire(); len(expired) != 0 {
		t.Fatalf("early expiry %v", expired)
	}
	clock.now = clock.now.Add(30 * time.Second)
	if expired := manager.Expire(); len(expired) != 0 {
		t.Fatalf("early expiry %v", expired)
	}
	clock.now = clock.now.Add(31 * time.Second)
	expired := manager.Expire()
	if len(expired) != 1 || expired[0] != 1 {
		t.Fatalf("expiry %v", expired)
	}
	if manager.Pending() != 1 {
		t.Fatalf("pending %d", manager.Pending())
	}
	removed := manager.Flush()
	if len(removed) != 1 || removed[0] != 2 {
		t.Fatalf("flush %v", removed)
	}
	t.Logf("ttl: read 1 of 2 -> expired id 1 after 60s, flush cleared id 2")
}

func TestSecretChatTTLServiceNegotiation(t *testing.T) {
	server, sideA, sideB := newRelay(t)
	ctx := context.Background()
	chatA, chatB := handshakePair(t, ctx, server, sideA, sideB)
	if err := chatA.SetMessageTTL(ctx, 90); err != nil {
		t.Fatal(err)
	}
	decoded, err := chatB.HandleMessage(server.inboxB[len(server.inboxB)-1])
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Action.Name != "decryptedMessageActionSetMessageTTL" {
		t.Fatalf("action %s", decoded.Action.Name)
	}
	if chatB.TTL().Duration() != 90*time.Second {
		t.Fatalf("ttl %v", chatB.TTL().Duration())
	}
	id, err := chatA.SendMessage(ctx, "self destruct later", 90)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err = chatB.HandleMessage(server.inboxB[len(server.inboxB)-1])
	if err != nil {
		t.Fatal(err)
	}
	if decoded.TTL != 90 || decoded.RandomID != id {
		t.Fatalf("ttl field %d", decoded.TTL)
	}
	if err := chatB.MarkRead(ctx, id); err != nil {
		t.Fatal(err)
	}
	if chatB.TTL().Pending() != 1 {
		t.Fatalf("pending %d", chatB.TTL().Pending())
	}
	t.Logf("ttl-negotiation: action propagated, message %d tracked after read", id)
}

func TestSecretChatRejectsTamperedDH(t *testing.T) {
	server, sideA, sideB := newRelay(t)
	ctx := context.Background()
	composite := new(big.Int).Sub(core.KnownDHGroup().P, big.NewInt(2)).Bytes()
	server.tamperP = composite
	user := tl.Dynamic{Name: "inputUser", Fields: map[string]any{"user_id": int64(2), "access_hash": int64(9)}}
	if _, err := RequestChat(ctx, sideA, user, rand.Reader); err == nil {
		t.Fatal("composite p accepted")
	}
	server.tamperP = nil
	chatA, err := RequestChat(ctx, sideA, user, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	requested := tl.Dynamic{
		Name: "encryptedChatRequested",
		Fields: map[string]any{
			"id":             int32(17),
			"access_hash":    int64(4242),
			"date":           int32(1),
			"admin_id":       int64(1),
			"participant_id": int64(2),
			"g_a":            server.gA,
		},
	}
	one := make([]byte, core.DHKeySize)
	one[core.DHKeySize-1] = 1
	requested.Fields["g_a"] = one
	if _, err := AcceptChat(ctx, sideB, requested, rand.Reader); err == nil {
		t.Fatal("g_a = 1 accepted")
	}
	zero := make([]byte, core.DHKeySize)
	requested.Fields["g_a"] = zero
	if _, err := AcceptChat(ctx, sideB, requested, rand.Reader); err == nil {
		t.Fatal("g_a = 0 accepted")
	}
	order := core.KnownDHGroup().P
	pMinus := new(big.Int).Sub(order, big.NewInt(1)).Bytes()
	requested.Fields["g_a"] = core.DHPad(pMinus)
	if _, err := AcceptChat(ctx, sideB, requested, rand.Reader); err == nil {
		t.Fatal("g_a = p-1 accepted")
	}
	tampered := new(big.Int).Mul(new(big.Int).SetBytes(server.gA), big.NewInt(4))
	tampered.Mod(tampered, order)
	requested.Fields["g_a"] = core.DHPad(tampered.Bytes())
	chatTampered, err := AcceptChat(ctx, sideB, requested, rand.Reader)
	if err != nil {
		t.Fatalf("mitm accept: %v", err)
	}
	if err := chatA.CompleteExchange(server.lastGB); err != nil {
		t.Fatal(err)
	}
	good, err := chatTampered.Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	if err := chatA.VerifyFingerprint(good); err == nil {
		t.Fatal("mitm fingerprints aligned")
	}
	t.Logf("dh-tamper: composite p, g=0/1/p-1 rejected; mitm g_a yields diverging fingerprints")
}

func TestSecretChatFingerprintMismatchRejected(t *testing.T) {
	server, sideA, sideB := newRelay(t)
	ctx := context.Background()
	chatA, chatB := handshakePair(t, ctx, server, sideA, sideB)
	var wrong [8]byte
	wrong[0] = 0xff
	if err := chatA.VerifyFingerprint(wrong); err == nil {
		t.Fatal("wrong fingerprint accepted")
	}
	good, err := chatB.Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	if err := chatA.VerifyFingerprint(good); err != nil {
		t.Fatal(err)
	}
	badData := make([]byte, 64)
	copy(badData, good[:])
	if _, err := chatB.HandleMessage(badData); err == nil {
		t.Fatal("garbage accepted")
	}
	t.Logf("fingerprint: wrong value rejected, garbage payload rejected")
}

func TestSecretChatAEADInterface(t *testing.T) {
	aead, err := crypto.ResolveAEAD("gtg-secret-chat-mtproto2")
	if err != nil {
		t.Fatal(err)
	}
	key := make([]byte, aead.KeySize())
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	nonce := []byte{0}
	plain := []byte("payload through crypto AEAD interface")
	sealed, err := aead.Seal(nil, nonce, key, plain, nil)
	if err != nil {
		t.Fatal(err)
	}
	opened, err := aead.Open(nil, nonce, key, sealed, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(opened, plain) {
		t.Fatal("aead mismatch")
	}
	if _, err := aead.Open(nil, []byte{1, 2}, key, sealed, nil); err == nil {
		t.Fatal("bad nonce accepted")
	}
	t.Logf("aead-interface: %s round-trip ok, bad nonce rejected", aead.ID())
}

func handshakePair(t *testing.T, ctx context.Context, server *relayServer, sideA, sideB *relaySide) (*Chat, *Chat) {
	t.Helper()
	user := tl.Dynamic{Name: "inputUser", Fields: map[string]any{"user_id": int64(2), "access_hash": int64(9)}}
	chatA, err := RequestChat(ctx, sideA, user, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	requested := tl.Dynamic{
		Name: "encryptedChatRequested",
		Fields: map[string]any{
			"id":             int32(17),
			"access_hash":    int64(4242),
			"date":           int32(1),
			"admin_id":       int64(1),
			"participant_id": int64(2),
			"g_a":            server.gA,
		},
	}
	chatB, err := AcceptChat(ctx, sideB, requested, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := chatA.CompleteExchange(server.lastGB); err != nil {
		t.Fatal(err)
	}
	return chatA, chatB
}

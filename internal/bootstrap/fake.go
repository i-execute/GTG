package bootstrap

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"github.com/i-execute/GTG/internal/mask"
	"io"
	"math/big"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/i-execute/GTG/core"
	tlschema "github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

var ErrFake = errors.New("gtg: fake server rejected")

const fakeDHPrimeHex = "FFFFFFFFFFFFFFFFC90FDAA22168C234C4C6628B80DC1CD129024E088A67CC74020BBEA63B139B22514A08798E3404DDEF9519B3CD3A431B302B0A6DF25F14374FE1356D6D51C245E485B576625E7EC6F44C42E9A637ED6B0BFF5CB6F406B7EDEE386BFB5A899FA5AE9F24117C4B1FE649286651ECE45B3DC2007CB8A163BF0598DA48361C55D39A69163FA8FD24CF5F83655D23DCA3AD961C62F356208552BB9ED529077096966D670C354E4ABC9804F1746C08CA18217C32905E462E36CE3BE39E772C180E86039B2783A2EC07A28FB5C55DF06F4C52C9DE2BCBF6955817183995497CEA956AE515D2261898FA051015728E5A8AACAA68FFFFFFFFFFFFFFFF"

var (
	fakePrimeOnce  sync.Once
	fakePrimeValue []byte
	fakeKeyOnce    sync.Once
	fakeKeyError   error
	fakeKeyValue   *rsa.PrivateKey
	fakeKeyCore    core.RSAPublicKey
	fakeKeyFingerp uint64
)

func fakeDHPrime() []byte {
	fakePrimeOnce.Do(func() {
		decoded, err := hex.DecodeString(fakeDHPrimeHex)
		if err != nil || len(decoded) != 256 {
			fakePrimeValue = nil
			return
		}
		fakePrimeValue = decoded
	})
	return fakePrimeValue
}

func fakeRSAKey() (*rsa.PrivateKey, core.RSAPublicKey, uint64, error) {
	fakeKeyOnce.Do(func() {
		key, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			fakeKeyError = err
			return
		}
		exponent := big.NewInt(int64(key.E)).Bytes()
		public := core.RSAPublicKey{Modulus: key.N.Bytes(), Exponent: exponent}
		fingerprint, err := core.RSAFingerprint(public)
		if err != nil {
			fakeKeyError = err
			return
		}
		fakeKeyValue = key
		fakeKeyCore = public
		fakeKeyFingerp = fingerprint
	})
	return fakeKeyValue, fakeKeyCore, fakeKeyFingerp, fakeKeyError
}

type FakeHandler func(request tl.Dynamic) ([]byte, error)

type FakeConfig struct {
	AuthKey            []byte
	Handshake          bool
	Salt               [8]byte
	Handler            FakeHandler
	ObserveRequest     func(tl.Dynamic)
	ConcurrentHandlers bool
}

type FakeServer struct {
	sendMu   sync.Mutex
	listener net.Listener
	config   FakeConfig
	rsaKey   *rsa.PrivateKey
	pub      core.RSAPublicKey
	fingerp  uint64
	box      *packetBox
	mu       sync.Mutex
	conns    map[*Connection]struct{}
	session  [8]byte
	salt     [8]byte
	ids      messageIDs
	seq      uint32
	handler  FakeHandler
	schema   atomic.Pointer[tl.Schema]
	wg       sync.WaitGroup
	closed   atomic.Bool

	Requests       atomic.Int64
	Acks           atomic.Int64
	BadSaltOnce    atomic.Bool
	BadMsgOnce     atomic.Bool
	GzipOnce       atomic.Bool
	FloodOnce      atomic.Bool
	ContainerOnce  atomic.Bool
	NewSessionOnce atomic.Bool
	DupOnce        atomic.Bool
	lastConn       *Connection
}

func (x *FakeServer) Push(value tl.Dynamic) error {
	body, err := x.requestSchema().Encode(value)
	if err != nil {
		return err
	}
	defer clear(body)
	x.mu.Lock()
	connection := x.lastConn
	session := x.session
	x.mu.Unlock()
	if connection == nil {
		return ErrFake
	}
	return x.send(connection, session, body)
}

func StartFake(config FakeConfig) (*FakeServer, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	server := &FakeServer{
		listener: listener,
		config:   config,
		conns:    make(map[*Connection]struct{}),
		salt:     config.Salt,
		handler:  config.Handler,
	}
	if config.Handshake {
		key, public, fingerprint, keyErr := fakeRSAKey()
		if keyErr != nil {
			_ = listener.Close()
			return nil, keyErr
		}
		server.rsaKey = key
		server.pub = public
		server.fingerp = fingerprint
	}
	if len(config.AuthKey) == 256 {
		box, boxErr := newPacketBox(config.AuthKey)
		if boxErr != nil {
			_ = listener.Close()
			return nil, boxErr
		}
		server.box = box
	}
	if len(fakeDHPrime()) != 256 {
		_ = listener.Close()
		return nil, ErrFake
	}
	server.wg.Add(1)
	go server.accept()
	return server, nil
}

func (x *FakeServer) Addr() string {
	return x.listener.Addr().String()
}

func (x *FakeServer) PublicKey() (core.RSAPublicKey, uint64) {
	return x.pub, x.fingerp
}

// SetSchema lets a test decode requests with a schema other than the
// generated one (e.g. a fixture with tomorrow's methods).
func (x *FakeServer) SetSchema(schema *tl.Schema) {
	x.schema.Store(schema)
}

func (x *FakeServer) requestSchema() *tl.Schema {
	if schema := x.schema.Load(); schema != nil {
		return schema
	}
	return tlschema.Builtin()
}

func (x *FakeServer) SetHandler(handler FakeHandler) {
	x.mu.Lock()
	x.handler = handler
	x.mu.Unlock()
}

func (x *FakeServer) SetSalt(salt [8]byte) {
	x.mu.Lock()
	x.salt = salt
	x.mu.Unlock()
}

func (x *FakeServer) DropClients() {
	x.mu.Lock()
	defer x.mu.Unlock()
	for connection := range x.conns {
		_ = connection.Close()
	}
}

func (x *FakeServer) Close() error {
	if x.closed.Swap(true) {
		return nil
	}
	err := x.listener.Close()
	x.DropClients()
	x.wg.Wait()
	x.mu.Lock()
	if x.box != nil {
		x.box.destroy()
		x.box = nil
	}
	x.mu.Unlock()
	return err
}

func (x *FakeServer) accept() {
	defer x.wg.Done()
	for {
		conn, err := x.listener.Accept()
		if err != nil {
			return
		}
		x.wg.Add(1)
		go func() {
			defer x.wg.Done()
			x.serve(conn)
		}()
	}
}

func (x *FakeServer) serve(conn net.Conn) {
	connection := &Connection{connection: conn, transport: Intermediate}
	x.mu.Lock()
	if x.closed.Load() {
		x.mu.Unlock()
		_ = connection.Close()
		return
	}
	x.conns[connection] = struct{}{}
	x.mu.Unlock()
	defer func() {
		_ = connection.Close()
		x.mu.Lock()
		delete(x.conns, connection)
		x.mu.Unlock()
	}()
	opening, err := connection.ReadPacket()
	if err != nil || len(opening) != 4 || binary.LittleEndian.Uint32(opening) != 0xeeeeeeee {
		return
	}
	first, err := connection.ReadPacket()
	if err != nil {
		return
	}
	if len(first) >= 8 && binary.LittleEndian.Uint64(first[:8]) == 0 {
		if !x.config.Handshake {
			return
		}
		if err := x.servePlain(connection, first); err != nil {
			return
		}
		first, err = connection.ReadPacket()
		if err != nil {
			return
		}
	}
	x.serveEncrypted(connection, first)
}

func (x *FakeServer) replyPlain(connection *Connection, body []byte) error {
	x.sendMu.Lock()
	defer x.sendMu.Unlock()
	x.mu.Lock()
	id := x.ids.next(time.Now()) | 1
	x.mu.Unlock()
	packet := encodePlain(id, body)
	defer clear(packet)
	return connection.WritePacket(packet)
}

func (x *FakeServer) servePlain(connection *Connection, first []byte) error {
	_, body, err := decodePlain(first)
	if err != nil {
		return err
	}
	prime := fakeDHPrime()
	var nonce [16]byte
	var serverNonce [16]byte
	var newNonce [32]byte
	var material core.TemporaryAES
	var secret []byte
	defer clear(secret)
	for firstMessage := true; ; firstMessage = false {
		if !firstMessage {
			packet, err := connection.ReadPacket()
			if err != nil {
				return err
			}
			_, next, err := decodePlain(packet)
			if err != nil {
				clear(packet)
				return err
			}
			body = append(body[:0:0], next...)
			clear(packet)
		}
		if len(body) < 4 {
			return ErrFake
		}
		switch binary.LittleEndian.Uint32(body[:4]) {
		case constructorReqPQMulti:
			if len(body) < 20 {
				return ErrFake
			}
			copy(nonce[:], body[4:20])
			if _, err := io.ReadFull(rand.Reader, serverNonce[:]); err != nil {
				return err
			}
			product := new(big.Int).Mul(big.NewInt(1000003), big.NewInt(1000033))
			pq := product.Bytes()
			product.SetInt64(0)
			out := encoder{data: make([]byte, 0, 80)}
			out.u32(constructorResPQ)
			out.fixed(nonce[:])
			out.fixed(serverNonce[:])
			out.bytes(pq)
			out.u32(constructorVector)
			out.i32(1)
			out.u64(x.fingerp)
			clear(pq)
			if err := x.replyPlain(connection, out.data); err != nil {
				return err
			}
		case constructorReqDHParams:
			in := decoder{data: body}
			if _, err := in.u32(); err != nil {
				return err
			}
			clientNonce, err := in.fixed(16)
			if err != nil {
				return err
			}
			clientServerNonce, err := in.fixed(16)
			if err != nil {
				return err
			}
			if _, err := in.bytes(256); err != nil {
				return err
			}
			if _, err := in.bytes(256); err != nil {
				return err
			}
			fingerprint, err := in.u64()
			if err != nil {
				return err
			}
			encrypted, err := in.bytes(1 << 20)
			if err != nil || in.remaining() != 0 {
				return ErrFake
			}
			if subtle.ConstantTimeCompare(clientNonce, nonce[:]) != 1 || subtle.ConstantTimeCompare(clientServerNonce, serverNonce[:]) != 1 || fingerprint != x.fingerp {
				return ErrFake
			}
			inner, err := fakeRSADecryptPad(encrypted, x.rsaKey)
			if err != nil {
				return err
			}
			parsed, err := fakeParsePQInner(inner)
			clear(inner)
			if err != nil {
				return err
			}
			if subtle.ConstantTimeCompare(parsed.nonce[:], nonce[:]) != 1 || subtle.ConstantTimeCompare(parsed.serverNonce[:], serverNonce[:]) != 1 {
				return ErrFake
			}
			copy(newNonce[:], parsed.newNonce[:])
			material, err = core.DeriveHandshakeTemporaryAES(newNonce[:], serverNonce[:])
			if err != nil {
				return err
			}
			secret, err = core.GenerateDHSecret(prime, rand.Reader)
			if err != nil {
				return err
			}
			base := []byte{2}
			public, err := core.ModExp(base, secret, prime)
			if err != nil {
				return err
			}
			public = pad256(public)
			dhInner := encoder{data: make([]byte, 0, 320)}
			dhInner.u32(constructorServerDHInner)
			dhInner.fixed(nonce[:])
			dhInner.fixed(serverNonce[:])
			dhInner.i32(2)
			dhInner.bytes(prime)
			dhInner.bytes(public)
			dhInner.i32(int32(time.Now().Unix()))
			clear(public)
			answer, err := core.EncryptDHAnswer(dhInner.data, material, rand.Reader)
			if err != nil {
				return err
			}
			out := encoder{data: make([]byte, 0, len(answer)+64)}
			out.u32(constructorServerDHParamsOK)
			out.fixed(nonce[:])
			out.fixed(serverNonce[:])
			out.bytes(answer)
			clear(answer)
			if err := x.replyPlain(connection, out.data); err != nil {
				return err
			}
		case constructorSetClientDH:
			in := decoder{data: body}
			if _, err := in.u32(); err != nil {
				return err
			}
			clientNonce, err := in.fixed(16)
			if err != nil {
				return err
			}
			clientServerNonce, err := in.fixed(16)
			if err != nil {
				return err
			}
			encrypted, err := in.bytes(1 << 20)
			if err != nil || in.remaining() != 0 {
				return ErrFake
			}
			if subtle.ConstantTimeCompare(clientNonce, nonce[:]) != 1 || subtle.ConstantTimeCompare(clientServerNonce, serverNonce[:]) != 1 {
				return ErrFake
			}
			inner, err := fakeDecryptClientDH(encrypted, material)
			clear(encrypted)
			if err != nil {
				return err
			}
			parsed, err := fakeParseClientDH(inner)
			clear(inner)
			if err != nil {
				return err
			}
			if subtle.ConstantTimeCompare(parsed.nonce[:], nonce[:]) != 1 || subtle.ConstantTimeCompare(parsed.serverNonce[:], serverNonce[:]) != 1 {
				return ErrFake
			}
			authKey, err := core.ComputeDHAuthKey(prime, parsed.public, secret)
			if err != nil {
				return err
			}
			hash, err := core.NewNonceHash(newNonce[:], authKey, 1)
			if err != nil {
				clear(authKey)
				return err
			}
			out := encoder{data: make([]byte, 0, 64)}
			out.u32(constructorDHGenOK)
			out.fixed(nonce[:])
			out.fixed(serverNonce[:])
			out.fixed(hash[:])
			salt, err := core.ServerSalt(newNonce[:], serverNonce[:])
			if err != nil {
				clear(authKey)
				return err
			}
			box, err := newPacketBox(authKey)
			if err != nil {
				clear(authKey)
				return err
			}
			x.mu.Lock()
			if x.box != nil {
				x.box.destroy()
			}
			x.box = box
			x.salt = salt
			x.mu.Unlock()
			return x.replyPlain(connection, out.data)
		default:
			return ErrFake
		}
	}
}

type fakePQInner struct {
	nonce       [16]byte
	serverNonce [16]byte
	newNonce    [32]byte
}

func fakeParsePQInner(data []byte) (fakePQInner, error) {
	var out fakePQInner
	in := decoder{data: data}
	constructor, err := in.u32()
	if err != nil || constructor != constructorPQInnerDataDC {
		return out, ErrFake
	}
	if _, err := in.bytes(1 << 16); err != nil {
		return out, err
	}
	if _, err := in.bytes(1 << 16); err != nil {
		return out, err
	}
	if _, err := in.bytes(1 << 16); err != nil {
		return out, err
	}
	nonce, err := in.fixed(16)
	if err != nil {
		return out, err
	}
	copy(out.nonce[:], nonce)
	serverNonce, err := in.fixed(16)
	if err != nil {
		return out, err
	}
	copy(out.serverNonce[:], serverNonce)
	newNonce, err := in.fixed(32)
	if err != nil {
		return out, err
	}
	copy(out.newNonce[:], newNonce)
	return out, nil
}

type fakeClientDH struct {
	nonce       [16]byte
	serverNonce [16]byte
	public      []byte
}

func fakeParseClientDH(data []byte) (fakeClientDH, error) {
	var out fakeClientDH
	in := decoder{data: data}
	constructor, err := in.u32()
	if err != nil || constructor != constructorClientDHInner {
		return out, ErrFake
	}
	nonce, err := in.fixed(16)
	if err != nil {
		return out, err
	}
	copy(out.nonce[:], nonce)
	serverNonce, err := in.fixed(16)
	if err != nil {
		return out, err
	}
	copy(out.serverNonce[:], serverNonce)
	if _, err := in.u64(); err != nil {
		return out, err
	}
	public, err := in.bytes(256)
	if err != nil || len(public) != 256 || in.remaining() != 0 {
		return out, ErrFake
	}
	out.public = append([]byte(nil), public...)
	return out, nil
}

func fakeRSADecryptPad(ciphertext []byte, key *rsa.PrivateKey) ([]byte, error) {
	if key == nil || len(ciphertext) != 256 {
		return nil, ErrFake
	}
	value := new(big.Int).SetBytes(ciphertext)
	if value.Cmp(key.N) >= 0 {
		value.SetInt64(0)
		return nil, ErrFake
	}
	message := new(big.Int).Exp(value, key.D, key.N)
	candidate := make([]byte, 256)
	message.FillBytes(candidate)
	message.SetInt64(0)
	value.SetInt64(0)
	var temporary [32]byte
	copy(temporary[:], candidate[:32])
	mask := sha256.Sum256(candidate[32:])
	for index := range temporary {
		temporary[index] ^= mask[index]
	}
	ige, err := core.NewIGE(temporary[:])
	if err != nil {
		clear(candidate)
		return nil, ErrFake
	}
	plain := make([]byte, 224)
	err = ige.Decrypt(plain, candidate[32:], make([]byte, 32))
	ige.Destroy()
	clear(candidate)
	if err != nil {
		clear(plain)
		return nil, ErrFake
	}
	padded := make([]byte, 192)
	for index := range padded {
		padded[index] = plain[191-index]
	}
	expected := sha256.Sum256(append(temporary[:], padded...))
	if subtle.ConstantTimeCompare(expected[:], plain[192:]) != 1 {
		clear(plain)
		clear(padded)
		return nil, ErrFake
	}
	clear(plain)
	return padded, nil
}

func fakeDecryptClientDH(ciphertext []byte, material core.TemporaryAES) ([]byte, error) {
	if len(ciphertext) < 36 || len(ciphertext)&15 != 0 {
		return nil, ErrFake
	}
	ige, err := core.NewIGE(material.Key[:])
	if err != nil {
		return nil, ErrFake
	}
	plain := make([]byte, len(ciphertext))
	err = ige.Decrypt(plain, ciphertext, material.IV[:])
	ige.Destroy()
	if err != nil {
		clear(plain)
		return nil, ErrFake
	}
	for length := len(plain) - 20; length >= 4; length-- {
		digest := sha1.Sum(plain[20 : 20+length])
		if subtle.ConstantTimeCompare(digest[:], plain[:20]) == 1 {
			out := append([]byte(nil), plain[20:20+length]...)
			clear(plain)
			return out, nil
		}
	}
	clear(plain)
	return nil, ErrFake
}

func (x *FakeServer) serveEncrypted(connection *Connection, first []byte) {
	packet := first
	for {
		if err := x.handlePacket(connection, packet); err != nil {
			return
		}
		next, err := connection.ReadPacket()
		if err != nil {
			return
		}
		packet = next
	}
}

func (x *FakeServer) handlePacket(connection *Connection, packet []byte) error {
	x.mu.Lock()
	box := x.box
	handler := x.handler
	x.mu.Unlock()
	if box == nil {
		return ErrFake
	}
	plain, err := box.open(packet, false)
	if err != nil {
		return err
	}
	if len(plain) < 32 {
		clear(plain)
		return ErrFake
	}
	length := int(binary.LittleEndian.Uint32(plain[28:32]))
	if length < 4 || length&3 != 0 || length > len(plain)-32 {
		clear(plain)
		return ErrFake
	}
	var session [8]byte
	copy(session[:], plain[8:16])
	outer := binary.LittleEndian.Uint64(plain[16:24])
	body := append([]byte(nil), plain[32:32+length]...)
	x.mu.Lock()
	x.session = session
	x.lastConn = connection
	x.mu.Unlock()
	clear(plain)
	if x.config.ConcurrentHandlers {
		x.wg.Add(1)
		go func() {
			defer x.wg.Done()
			defer clear(body)
			if err := x.dispatch(connection, session, outer, body, handler); err != nil {
				_ = connection.Close()
			}
		}()
		return nil
	}
	err = x.dispatch(connection, session, outer, body, handler)
	clear(body)
	return err
}

func (x *FakeServer) dispatch(connection *Connection, session [8]byte, outer uint64, body []byte, handler FakeHandler) error {
	if len(body) < 4 {
		return nil
	}
	constructor := binary.LittleEndian.Uint32(body[:4])
	switch constructor {
	case constructorMessageContainer:
		for _, item := range unpackMessages(body) {
			err := x.dispatch(connection, session, outer, item, handler)
			clear(item)
			if err != nil {
				return err
			}
		}
		return nil
	case 0x62d6b459:
		x.Acks.Add(1)
		return nil
	case 0xb921bd04:
		if len(body) != 8 {
			return ErrEncrypted
		}
		count := binary.LittleEndian.Uint32(body[4:])
		if count < 1 || count > 64 {
			return ErrEncrypted
		}
		now := int32(time.Now().Unix())
		salts := make([]any, count)
		for i := range salts {
			salts[i] = tl.Dynamic{Name: "future_salt", Fields: map[string]any{"valid_since": now + int32(i)*1800, "valid_until": now + int32(i+1)*1800, "salt": int64(binary.LittleEndian.Uint64(x.currentSalt()))}}
		}
		return x.sendDynamic(connection, session, tl.Dynamic{Name: "future_salts", Fields: map[string]any{"req_msg_id": int64(outer), "now": now, "salts": salts}})
	case 0x7abe77ec, constructorPingDelayDisconnect:
		if len(body) < 12 {
			return nil
		}
		pingID := binary.LittleEndian.Uint64(body[4:12])
		out := encoder{data: make([]byte, 0, 24)}
		out.u32(constructorPong)
		out.u64(outer)
		out.u64(pingID)
		return x.send(connection, session, out.data)
	case 0x3072cfa1:
		in := decoder{data: body}
		if _, err := in.u32(); err != nil {
			return nil
		}
		packed, err := in.bytes(1 << 20)
		if err != nil {
			return nil
		}
		reader, err := gzip.NewReader(bytes.NewReader(packed))
		if err != nil {
			clear(packed)
			return nil
		}
		plain, err := io.ReadAll(io.LimitReader(reader, 1<<20))
		_ = reader.Close()
		clear(packed)
		if err != nil {
			clear(plain)
			return nil
		}
		err = x.dispatch(connection, session, outer, plain, handler)
		clear(plain)
		return err
	}
	schema := x.requestSchema()
	declaration, ok := schema.Constructor(constructor)
	if !ok || !declaration.Function {
		return nil
	}
	value, unknown, err := schema.Decode(body)
	if err != nil || unknown != nil {
		return nil
	}
	x.Requests.Add(1)
	if x.BadSaltOnce.Swap(false) {
		response := tl.Dynamic{Name: "bad_server_salt", Fields: map[string]any{
			"bad_msg_id":      int64(outer),
			"bad_msg_seqno":   int32(0),
			"error_code":      int32(48),
			"new_server_salt": int64(binary.LittleEndian.Uint64(x.currentSalt())),
		}}
		return x.sendDynamic(connection, session, response)
	}
	if x.BadMsgOnce.Swap(false) {
		response := tl.Dynamic{Name: "bad_msg_notification", Fields: map[string]any{
			"bad_msg_id":    int64(outer),
			"bad_msg_seqno": int32(0),
			"error_code":    int32(16),
		}}
		return x.sendDynamic(connection, session, response)
	}
	if x.FloodOnce.Swap(false) {
		payload, err := tlschema.Builtin().Encode(tl.Dynamic{Name: "rpc_error", Fields: map[string]any{
			"error_code":    int32(420),
			"error_message": "FLOOD_WAIT_1",
		}})
		if err != nil {
			return err
		}
		result := make([]byte, 12+len(payload))
		binary.LittleEndian.PutUint32(result[:4], constructorRPCResult)
		binary.LittleEndian.PutUint64(result[4:12], outer)
		copy(result[12:], payload)
		clear(payload)
		return x.send(connection, session, result)
	}
	if x.config.ObserveRequest != nil {
		x.config.ObserveRequest(value)
	}
	request := fakeUnwrap(value)
	var payload []byte
	if handler != nil {
		payload, err = handler(request)
		if err != nil {
			return err
		}
	} else {
		payload, err = fakeDefaultResult(request.Name)
		if err != nil {
			return err
		}
	}
	defer clear(payload)
	result := make([]byte, 12+len(payload))
	binary.LittleEndian.PutUint32(result[:4], constructorRPCResult)
	binary.LittleEndian.PutUint64(result[4:12], outer)
	copy(result[12:], payload)
	if x.GzipOnce.Swap(false) {
		var buffer bytes.Buffer
		writer := gzip.NewWriter(&buffer)
		if _, err := writer.Write(result); err != nil {
			_ = writer.Close()
			return err
		}
		if err := writer.Close(); err != nil {
			return err
		}
		packed := encoder{data: make([]byte, 0, buffer.Len()+8)}
		packed.u32(0x3072cfa1)
		packed.bytes(buffer.Bytes())
		result = packed.data
	}
	messages := [][]byte{result}
	if x.DupOnce.Swap(false) {
		duplicate := make([]byte, 12)
		binary.LittleEndian.PutUint32(duplicate[:4], constructorRPCResult)
		binary.LittleEndian.PutUint64(duplicate[4:12], outer+4)
		messages = append([][]byte{duplicate}, messages...)
	}
	if x.NewSessionOnce.Swap(false) {
		x.mu.Lock()
		salt := x.salt
		x.mu.Unlock()
		sessionCreated := tl.Dynamic{Name: "new_session_created", Fields: map[string]any{
			"first_msg_id": int64(outer),
			"unique_id":    int64(0),
			"server_salt":  int64(binary.LittleEndian.Uint64(salt[:])),
		}}
		encoded, encodeErr := tlschema.Builtin().Encode(sessionCreated)
		if encodeErr != nil {
			return encodeErr
		}
		messages = append([][]byte{encoded}, messages...)
	}
	if x.ContainerOnce.Swap(false) || len(messages) > 1 {
		return x.send(connection, session, x.makeContainer(messages))
	}
	return x.send(connection, session, result)
}

func (x *FakeServer) currentSalt() []byte {
	x.mu.Lock()
	defer x.mu.Unlock()
	salt := x.salt
	return salt[:]
}

func (x *FakeServer) sendDynamic(connection *Connection, session [8]byte, value tl.Dynamic) error {
	body, err := tlschema.Builtin().Encode(value)
	if err != nil {
		return err
	}
	defer clear(body)
	return x.send(connection, session, body)
}

func (x *FakeServer) send(connection *Connection, session [8]byte, body []byte) error {
	x.sendMu.Lock()
	defer x.sendMu.Unlock()
	x.mu.Lock()
	box := x.box
	salt := x.salt
	x.seq++
	seq := x.seq
	msgID := x.ids.next(time.Now()) | 1
	x.mu.Unlock()
	if box == nil {
		return ErrFake
	}
	payload := make([]byte, 32+len(body))
	copy(payload[:8], salt[:])
	copy(payload[8:16], session[:])
	binary.LittleEndian.PutUint64(payload[16:24], msgID)
	binary.LittleEndian.PutUint32(payload[24:28], seq)
	binary.LittleEndian.PutUint32(payload[28:32], uint32(len(body)))
	copy(payload[32:], body)
	packet, err := box.seal(payload, false)
	clear(payload)
	if err != nil {
		return err
	}
	defer clear(packet)
	return connection.WritePacket(packet)
}

func (x *FakeServer) makeContainer(messages [][]byte) []byte {
	out := make([]byte, 8, 8+sumContainerSizes(messages))
	binary.LittleEndian.PutUint32(out[:4], constructorMessageContainer)
	binary.LittleEndian.PutUint32(out[4:8], uint32(len(messages)))
	x.mu.Lock()
	for _, item := range messages {
		header := make([]byte, 16)
		binary.LittleEndian.PutUint64(header[:8], x.ids.next(time.Now())|1)
		binary.LittleEndian.PutUint32(header[8:12], 0)
		binary.LittleEndian.PutUint32(header[12:16], uint32(len(item)))
		out = append(out, header...)
		out = append(out, item...)
	}
	x.mu.Unlock()
	return out
}

func sumContainerSizes(messages [][]byte) int {
	total := 0
	for _, item := range messages {
		total += len(item) + 16
	}
	return total
}

func fakeUnwrap(value tl.Dynamic) tl.Dynamic {
	for index := 0; index < 4; index++ {
		if value.Name != mask.InvokeWithLayer.String() && value.Name != mask.InitConnection.String() {
			break
		}
		query, ok := value.Fields["query"].(tl.Dynamic)
		if !ok {
			break
		}
		value = query
	}
	return value
}

func fakeDefaultResult(name string) ([]byte, error) {
	s := tlschema.Builtin()
	if name == mask.UsersGetUsers.String() {
		return fakeUserVector(42)
	}
	if name == mask.AuthImportBotAuthorization.String() {
		user, err := fakeDynamic(s, "user")
		if err != nil {
			return nil, err
		}
		user.Fields["id"] = int64(42)
		authorization, err := fakeDynamic(s, mask.AuthAuthorization.String())
		if err != nil {
			return nil, err
		}
		authorization.Fields["user"] = user
		return s.Encode(authorization)
	}
	declaration, ok := s.Declaration(name)
	if !ok {
		return nil, ErrFake
	}
	if declaration.Function {
		value, err := fakeBoxed(s, declaration.Result, 0)
		if err != nil {
			return nil, err
		}
		return s.Encode(value)
	}
	value, err := fakeDynamic(s, name)
	if err != nil {
		return nil, err
	}
	return s.Encode(value)
}

func FakeDefaultResult(name string) ([]byte, error) {
	return fakeDefaultResult(name)
}

func FakeDynamic(name string, overrides map[string]any) (tl.Dynamic, error) {
	value, err := fakeDynamic(tlschema.Builtin(), name)
	if err != nil {
		return tl.Dynamic{}, err
	}
	for key, item := range overrides {
		value.Fields[key] = item
	}
	return value, nil
}

func FakeUserVector(id int64) ([]byte, error) {
	return fakeUserVector(id)
}

func FakeUpdateNewMessage(id int32, userID int64, text string) (tl.Dynamic, error) {
	peer, err := FakeDynamic("peerUser", map[string]any{"user_id": userID})
	if err != nil {
		return tl.Dynamic{}, err
	}
	message, err := FakeDynamic("message", map[string]any{
		"id":      id,
		"date":    int32(100),
		"message": text,
		"peer_id": peer,
	})
	if err != nil {
		return tl.Dynamic{}, err
	}
	return FakeDynamic("updateNewMessage", map[string]any{
		"message":   message,
		"pts":       id,
		"pts_count": int32(1),
	})
}

func fakeUserVector(id int64) ([]byte, error) {
	s := tlschema.Builtin()
	user, err := fakeDynamic(s, "user")
	if err != nil {
		return nil, err
	}
	user.Fields["id"] = id
	encoded, err := s.Encode(user)
	if err != nil {
		return nil, err
	}
	defer clear(encoded)
	out := make([]byte, 8, 8+len(encoded))
	binary.LittleEndian.PutUint32(out[:4], constructorVector)
	binary.LittleEndian.PutUint32(out[4:8], 1)
	out = append(out, encoded...)
	return out, nil
}

func fakeDynamic(schema *tl.Schema, name string) (tl.Dynamic, error) {
	return fakeDynamicDepth(schema, name, 0)
}

func fakeDynamicDepth(schema *tl.Schema, name string, depth int) (tl.Dynamic, error) {
	if depth > 6 {
		return tl.Dynamic{}, ErrFake
	}
	declaration, ok := schema.Declaration(name)
	if !ok || declaration.Function {
		return tl.Dynamic{}, ErrFake
	}
	fields := make(map[string]any, len(declaration.Fields))
	for _, field := range declaration.Fields {
		if field.Flag >= 0 {
			continue
		}
		if field.Type == "#" {
			fields[field.Name] = int32(0)
			continue
		}
		if field.Type == "true" {
			continue
		}
		switch {
		case field.Type == "int":
			fields[field.Name] = int32(0)
		case field.Type == "long":
			fields[field.Name] = int64(0)
		case field.Type == "double":
			fields[field.Name] = float64(0)
		case field.Type == "string" || field.Type == "bytes":
			fields[field.Name] = ""
		case strings.HasPrefix(field.Type, "Vector<") || strings.HasPrefix(field.Type, "vector<"):
			fields[field.Name] = []any{}
		default:
			nested, err := fakeBoxed(schema, field.Type, depth+1)
			if err != nil {
				return tl.Dynamic{}, err
			}
			fields[field.Name] = nested
		}
	}
	return tl.Dynamic{Name: name, Fields: fields}, nil
}

func fakeBoxed(schema *tl.Schema, typeName string, depth int) (tl.Dynamic, error) {
	candidates := schema.Result(typeName)
	for _, candidate := range candidates {
		if candidate.Function {
			continue
		}
		return fakeDynamicDepth(schema, candidate.Name, depth)
	}
	return tl.Dynamic{}, ErrFake
}

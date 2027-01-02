package bootstrap

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

const (
	constructorPingDelayDisconnect uint32 = 0xf3427b8c
	constructorPong                uint32 = 0x347773c5
	constructorMessageContainer    uint32 = 0x73f1f8dc
	constructorRPCResult           uint32 = 0xf35c6d01
	constructorGzipPacked          uint32 = 0x3072cfa1
)

var ErrEncrypted = errors.New("gtg: bootstrap encrypted exchange failed")

type EncryptedSession struct {
	stream      atomic.Pointer[Stream]
	mu          sync.Mutex
	connection  *Connection
	box         *packetBox
	salt        [8]byte
	saltGen     uint32
	sessionID   [8]byte
	offset      int64
	messages    messageIDs
	sent        sentIDRing
	received    receivedIDs
	sequence    uint32
	futureSalts []FutureSalt
	diag        *diagRing
}

func DialExistingAuth(ctx context.Context, endpoint string, transport Transport, authKey []byte, serverSalt [8]byte, timeOffset int64) (*EncryptedSession, error) {
	return DialEncrypted(ctx, AuthResult{AuthKey: authKey, ServerSalt: serverSalt, TimeOffset: timeOffset, Endpoint: endpoint, Transport: transport})
}

func DialEncrypted(ctx context.Context, result AuthResult) (*EncryptedSession, error) {
	if len(result.AuthKey) != 256 || result.Endpoint == "" {
		return nil, ErrEncrypted
	}
	connection := result.connection
	var err error
	if connection == nil {
		connection, err = Dial(ctx, result.Endpoint, result.Transport)
		if err != nil {
			return nil, err
		}
	}
	box, err := newPacketBox(result.AuthKey)
	if err != nil {
		_ = connection.Close()
		return nil, ErrEncrypted
	}
	result.connection = nil
	out := &EncryptedSession{
		connection: connection,
		box:        box,
		salt:       result.ServerSalt,
		offset:     result.TimeOffset,
		diag:       newDiagRing(),
	}
	if _, err := io.ReadFull(rand.Reader, out.sessionID[:]); err != nil {
		out.Close()
		return nil, ErrEncrypted
	}
	if out.sessionID == [8]byte{} {
		out.sessionID[0] = 1
	}
	deadline := time.Now().Add(20 * time.Second)
	if value, ok := ctx.Deadline(); ok && value.Before(deadline) {
		deadline = value
	}
	if err := connection.SetDeadline(deadline); err != nil {
		out.Close()
		return nil, err
	}
	return out, nil
}

// DiagSnapshot returns a secret-free bounded snapshot of recent wire frame
// metadata (post-framing lengths, constructors, seq_no, msg_id deltas, salt
// generations, and transport errors) for live diagnostics.
func (x *EncryptedSession) DiagSnapshot() []FrameDiag {
	if x == nil || x.diag == nil {
		return nil
	}
	return x.diag.snapshot()
}

// SocketDiscarded reports whether the session has already removed its socket.
// It does not probe the peer or predict if the next exchange will succeed.
func (x *EncryptedSession) SocketDiscarded() bool {
	if x == nil {
		return true
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.connection == nil
}

func (x *EncryptedSession) Salt() [8]byte {
	if x == nil {
		return [8]byte{}
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.salt
}

func (x *EncryptedSession) TimeOffset() int64 {
	if x == nil {
		return 0
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.offset
}

func (x *EncryptedSession) Close() error {
	if x == nil {
		return nil
	}
	stream := x.stream.Load()
	if stream != nil {
		stream.Close()
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.box != nil {
		x.box.destroy()
		x.box = nil
	}
	clear(x.sessionID[:])
	clear(x.salt[:])
	clear(x.futureSalts)
	x.futureSalts = nil
	x.sent.clear()
	clear(x.received.heap)
	x.received = receivedIDs{}
	if x.connection != nil {
		err := x.connection.Close()
		x.connection = nil
		if stream != nil && errors.Is(err, net.ErrClosed) {
			return nil
		}
		return err
	}
	return nil
}

func (x *EncryptedSession) Ping(pingID uint64) error {
	return x.PingContext(context.Background(), pingID)
}

func (x *EncryptedSession) PingContext(ctx context.Context, pingID uint64) error {
	if x == nil || ctx == nil || pingID == 0 {
		return ErrEncrypted
	}
	body := make([]byte, 16)
	binary.LittleEndian.PutUint32(body[:4], constructorPingDelayDisconnect)
	binary.LittleEndian.PutUint64(body[4:12], pingID)
	binary.LittleEndian.PutUint32(body[12:16], 30)
	defer clear(body)
	_, messages, err := x.Exchange(ctx, body)
	defer clearMessages(messages)
	if err != nil {
		return err
	}
	for _, message := range messages {
		if containsPong(message, pingID) {
			return nil
		}
	}
	return ErrEncrypted
}

func (x *EncryptedSession) Exchange(ctx context.Context, body []byte) (requestID uint64, messages [][]byte, err error) {
	if x == nil || ctx == nil || len(body) < 4 {
		return 0, nil, ErrEncrypted
	}
	if err := ctx.Err(); err != nil {
		return 0, nil, err
	}
	if stream := x.stream.Load(); stream != nil {
		return stream.Exchange(ctx, body)
	}
	x.mu.Lock()
	if stream := x.stream.Load(); stream != nil {
		x.mu.Unlock()
		return stream.Exchange(ctx, body)
	}
	defer x.mu.Unlock()
	if x.connection == nil || x.box == nil {
		return 0, nil, ErrEncrypted
	}
	deadline := time.Now().Add(30 * time.Second)
	if value, ok := ctx.Deadline(); ok && value.Before(deadline) {
		deadline = value
	}
	if err := x.connection.SetDeadline(deadline); err != nil {
		return 0, nil, err
	}
	connection := x.connection
	var stopCancel func() bool
	var cancelDone chan struct{}
	if ctx.Done() != nil {
		cancelDone = make(chan struct{})
		stopCancel = context.AfterFunc(ctx, func() {
			_ = connection.SetDeadline(time.Now())
			close(cancelDone)
		})
	}
	defer func() {
		if stopCancel != nil && !stopCancel() {
			<-cancelDone
		}
		if cause := ctx.Err(); cause != nil {
			// An interrupted frame cannot safely be reused by the next RPC.
			_ = connection.Close()
			x.connection = nil
			clearMessages(messages)
			messages, err = nil, cause
		}
	}()
	request := borrowBytes(len(body))
	copy(request, body)
	defer releaseBytes(request)
	requestID = 0
	var lastServiceCode int32
	for retry := 0; retry < maxServiceAttempts; retry++ {
		work := borrowBytes(len(request))
		copy(work, request)
		var err error
		requestID, err = x.write(work, true)
		if err != nil {
			return 0, nil, err
		}
		var collected [][]byte
		for attempts := 0; attempts < 8; attempts++ {
			frame, err := x.readFrame()
			if err != nil {
				clearMessages(collected)
				return requestID, nil, err
			}
			messages := frameBodies(frame)
			resend, rejected := x.acceptService(messages)
			if err := x.ack(frame.acks); err != nil {
				clearMessages(messages)
				clearMessages(collected)
				return requestID, nil, err
			}
			if containsResponse(messages, requestID) {
				collected = append(collected, messages...)
				return requestID, collected, nil
			}
			if resend {
				for _, message := range messages {
					if retry, id := retryService(message); retry && id == rejected {
						lastServiceCode = int32(binary.LittleEndian.Uint32(message[16:20]))
					}
				}
				clearMessages(messages)
				if rejected == 0 || rejected == requestID {
					clearMessages(collected)
					break
				}
				continue
			}
			collected = append(collected, messages...)
		}
		clearMessages(collected)
	}
	return requestID, nil, serviceRetryFailure(lastServiceCode)
}

type sealedMeta struct {
	id       uint64
	seqNo    uint32
	ctor     uint32
	bodyLen  int
	plainLen int
	saltGen  uint32
}

func (x *EncryptedSession) write(body []byte, contentRelated bool) (uint64, error) {
	meta, packet, err := x.sealMessageMeta(body, contentRelated)
	if err != nil {
		return 0, err
	}
	defer releaseBytes(packet)
	framedLen, err := x.connection.WritePacketTracked(packet)
	if x.diag != nil {
		entry := FrameDiag{
			Direction:   "out",
			Constructor: meta.ctor,
			SeqNo:       meta.seqNo,
			BodyLen:     meta.bodyLen,
			PlainLen:    meta.plainLen,
			CipherLen:   len(packet),
			FramedLen:   framedLen,
			SaltGen:     meta.saltGen,
		}
		if err != nil {
			entry.Err = err.Error()
		}
		x.diag.record(entry, meta.id)
	}
	if err != nil {
		return 0, err
	}
	return meta.id, nil
}

// sealMessageMeta requires mu. Socket writes are deliberately separate so the
// streaming reader never waits for a mutex held by blocked network I/O.
func (x *EncryptedSession) sealMessageMeta(body []byte, contentRelated bool) (sealedMeta, []byte, error) {
	if len(body) < 4 || len(body)&3 != 0 || len(body) > 1<<20 {
		releaseBytes(body)
		return sealedMeta{}, nil, ErrEncrypted
	}
	ctor := binary.LittleEndian.Uint32(body[:4])
	bodyLen := len(body)
	payload := borrowBytes(32 + bodyLen)
	copy(payload[:8], x.salt[:])
	copy(payload[8:16], x.sessionID[:])
	messageID := x.messages.next(time.Now().Add(time.Duration(x.offset) * time.Second))
	x.sent.record(messageID)
	binary.LittleEndian.PutUint64(payload[16:24], messageID)
	sequence := x.sequence * 2
	if contentRelated {
		sequence++
		x.sequence++
	}
	binary.LittleEndian.PutUint32(payload[24:28], sequence)
	binary.LittleEndian.PutUint32(payload[28:32], uint32(bodyLen))
	copy(payload[32:], body)
	releaseBytes(body)
	packet, err := x.box.seal(payload, true)
	plainLen := len(payload)
	releaseBytes(payload)
	if err != nil {
		return sealedMeta{}, nil, ErrEncrypted
	}
	return sealedMeta{
		id:       messageID,
		seqNo:    sequence,
		ctor:     ctor,
		bodyLen:  bodyLen,
		plainLen: plainLen,
		saltGen:  x.saltGen,
	}, packet, nil
}

func (x *EncryptedSession) readFrame() (*incomingFrame, error) {
	for skips := 0; skips < 8; skips++ {
		packet, err := x.connection.ReadPacket()
		if err != nil {
			x.recordReadError(err)
			return nil, err
		}
		if len(packet) < 24 {
			clear(packet)
			continue
		}
		packet = encryptedTransportPacket(packet, x.connection.transport)
		frame, err := x.decodeIncoming(packet)
		clear(packet)
		if err != nil {
			x.recordReadError(err)
			return nil, err
		}
		if frame != nil {
			return frame, nil
		}
	}
	return nil, ErrEncrypted
}

func (x *EncryptedSession) recordReadError(err error) {
	if x == nil || x.diag == nil || err == nil {
		return
	}
	entry := FrameDiag{
		Direction: "err",
		SaltGen:   x.saltGen,
		Err:       err.Error(),
	}
	var te *TransportError
	if errors.As(err, &te) {
		entry.TransportCode = te.Code
	}
	x.diag.record(entry, 0)
}

func acknowledgement(ids []uint64) []byte {
	if len(ids) == 0 {
		return nil
	}
	body := make([]byte, 12+len(ids)*8)
	binary.LittleEndian.PutUint32(body, 0x62d6b459)
	binary.LittleEndian.PutUint32(body[4:], 0x1cb5c415)
	binary.LittleEndian.PutUint32(body[8:], uint32(len(ids)))
	for i, id := range ids {
		binary.LittleEndian.PutUint64(body[12+i*8:], id)
	}
	return body
}

func (x *EncryptedSession) ack(ids []uint64) error {
	body := acknowledgement(ids)
	if body == nil {
		return nil
	}
	_, err := x.write(body, false)
	return err
}

func containsPongResponse(messages [][]byte, requestID uint64) bool {
	for _, body := range messages {
		if len(body) == 20 && binary.LittleEndian.Uint32(body) == constructorPong && binary.LittleEndian.Uint64(body[4:12]) == requestID {
			return true
		}
	}
	return false
}

func unpackMessages(body []byte) [][]byte {
	if len(body) >= 4 && binary.LittleEndian.Uint32(body[:4]) == constructorGzipPacked {
		in := decoder{data: body}
		if _, err := in.u32(); err != nil {
			return nil
		}
		packed, err := in.bytes(1 << 20)
		if err != nil || in.remaining() != 0 {
			return nil
		}
		defer clear(packed)
		reader, err := gzip.NewReader(bytes.NewReader(packed))
		if err != nil {
			return nil
		}
		plain, err := io.ReadAll(io.LimitReader(reader, 1<<20))
		_ = reader.Close()
		if err != nil {
			clear(plain)
			return nil
		}
		messages := unpackMessages(plain)
		clear(plain)
		return messages
	}
	if len(body) < 8 || binary.LittleEndian.Uint32(body[:4]) != constructorMessageContainer {
		copyBody := borrowBytes(len(body))
		copy(copyBody, body)
		return [][]byte{copyBody}
	}
	count := int(binary.LittleEndian.Uint32(body[4:8]))
	if count < 0 || count > 64 {
		return nil
	}
	offset := 8
	result := make([][]byte, 0, count)
	for index := 0; index < count; index++ {
		if len(body)-offset < 16 {
			clearMessages(result)
			return nil
		}
		length := int(binary.LittleEndian.Uint32(body[offset+12 : offset+16]))
		if length < 4 || length&3 != 0 || len(body)-offset-16 < length {
			clearMessages(result)
			return nil
		}
		copyBody := borrowBytes(len(body[offset+16 : offset+16+length]))
		copy(copyBody, body[offset+16:offset+16+length])
		result = append(result, copyBody)
		offset += 16 + length
	}
	if offset != len(body) {
		clearMessages(result)
		return nil
	}
	return result
}

func clearMessages(values [][]byte) {
	for _, value := range values {
		releaseBytes(value)
	}
}

func containsRPCResult(messages [][]byte, requestID uint64) bool {
	for _, message := range messages {
		if len(message) >= 12 && binary.LittleEndian.Uint32(message[:4]) == constructorRPCResult && binary.LittleEndian.Uint64(message[4:12]) == requestID {
			return true
		}
	}
	return false
}

func containsPong(body []byte, pingID uint64) bool {
	if len(body) == 20 && binary.LittleEndian.Uint32(body[:4]) == constructorPong {
		return binary.LittleEndian.Uint64(body[12:20]) == pingID
	}
	if len(body) < 8 || binary.LittleEndian.Uint32(body[:4]) != constructorMessageContainer {
		return false
	}
	count := int(binary.LittleEndian.Uint32(body[4:8]))
	if count < 0 || count > 64 {
		return false
	}
	offset := 8
	for index := 0; index < count; index++ {
		if len(body)-offset < 16 {
			return false
		}
		length := int(binary.LittleEndian.Uint32(body[offset+12 : offset+16]))
		if length < 4 || length&3 != 0 || len(body)-offset-16 < length {
			return false
		}
		if containsPong(body[offset+16:offset+16+length], pingID) {
			return true
		}
		offset += 16 + length
	}
	return false
}

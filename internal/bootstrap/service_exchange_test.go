package bootstrap

import (
	"context"
	"encoding/binary"
	"net"
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/tlgen"
)

func TestExchangeServiceFramesReorderedDuplicateAndRetry(t *testing.T) {
	clientPipe, serverPipe := net.Pipe()
	defer clientPipe.Close()
	defer serverPipe.Close()
	key := make([]byte, 256)
	for index := range key {
		key[index] = byte(index + 1)
	}
	clientBox, err := newLegacyMTProto(key)
	if err != nil {
		t.Fatal(err)
	}
	defer clientBox.destroy()
	serverBox, err := newLegacyMTProto(key)
	if err != nil {
		t.Fatal(err)
	}
	defer serverBox.destroy()
	session := &EncryptedSession{connection: &Connection{connection: clientPipe, transport: Intermediate}, box: clientBox, sessionID: [8]byte{1, 2, 3, 4, 5, 6, 7, 8}}
	done := make(chan error, 1)
	go func() {
		peer := &Connection{connection: serverPipe, transport: Intermediate}
		first, err := receiveRequest(peer, serverBox)
		if err != nil {
			done <- err
			return
		}
		badSalt := serviceBadSalt(first.messageID, 0x1122334455667788)
		if err := sendResponse(peer, serverBox, first.sessionID, badSalt); err != nil {
			done <- err
			return
		}
		second, err := receiveRequest(peer, serverBox)
		if err != nil {
			done <- err
			return
		}
		future, err := serviceFutureSalts()
		if err != nil {
			done <- err
			return
		}
		defer clear(future)
		if err := sendResponse(peer, serverBox, second.sessionID, serviceContainer(future, future)); err != nil {
			done <- err
			return
		}
		done <- sendResponse(peer, serverBox, second.sessionID, serviceRPCResult(second.messageID))
	}()
	request := make([]byte, 16)
	binary.LittleEndian.PutUint32(request[:4], constructorPingDelayDisconnect)
	binary.LittleEndian.PutUint64(request[4:12], 77)
	binary.LittleEndian.PutUint32(request[12:16], 30)
	requestID, messages, err := session.Exchange(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	defer clearMessages(messages)
	if requestID == 0 || !containsRPCResult(messages, requestID) {
		t.Fatal("missing reordered rpc result")
	}
	if got := binary.LittleEndian.Uint64(session.salt[:]); got != 0x1122334455667788 {
		t.Fatalf("salt = %x", got)
	}
	if salt, ok := session.SaltAt(time.Unix(15, 0)); !ok || salt != 17 {
		t.Fatalf("future salt = %d %t", salt, ok)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

type fakeRequest struct {
	messageID uint64
	sessionID [8]byte
}

func receiveRequest(connection *Connection, box *legacyMTProto) (fakeRequest, error) {
	packet, err := connection.ReadPacket()
	if err != nil {
		return fakeRequest{}, err
	}
	defer clear(packet)
	plain, err := box.open(packet, false)
	if err != nil {
		return fakeRequest{}, err
	}
	defer clear(plain)
	if len(plain) < 36 {
		return fakeRequest{}, ErrEncrypted
	}
	var sessionID [8]byte
	copy(sessionID[:], plain[8:16])
	return fakeRequest{messageID: binary.LittleEndian.Uint64(plain[16:24]), sessionID: sessionID}, nil
}

func sendResponse(connection *Connection, box *legacyMTProto, sessionID [8]byte, body []byte) error {
	defer clear(body)
	payload := make([]byte, 32+len(body))
	copy(payload[8:16], sessionID[:])
	binary.LittleEndian.PutUint64(payload[16:24], 4)
	binary.LittleEndian.PutUint32(payload[24:28], 1)
	binary.LittleEndian.PutUint32(payload[28:32], uint32(len(body)))
	copy(payload[32:], body)
	packet, err := box.seal(payload, false)
	clear(payload)
	if err != nil {
		return err
	}
	err = connection.WritePacket(packet)
	clear(packet)
	return err
}

func serviceBadSalt(requestID uint64, salt uint64) []byte {
	body := make([]byte, 28)
	binary.LittleEndian.PutUint32(body[:4], 0xedab447b)
	binary.LittleEndian.PutUint64(body[4:12], requestID)
	binary.LittleEndian.PutUint32(body[12:16], 1)
	binary.LittleEndian.PutUint32(body[16:20], 48)
	binary.LittleEndian.PutUint64(body[20:28], salt)
	return body
}

func serviceFutureSalts() ([]byte, error) {
	return tlgen.Schema().Encode(tlgen.ConstructorFutureSalts_AE500895{FReqMsgId1: 1, FNow2: 10, FSalts3: []any{tlgen.ConstructorFutureSalt_0949D9DC{FValidSince1: 10, FValidUntil2: 20, FSalt3: 17}.Dynamic()}}.Dynamic())
}

func serviceRPCResult(requestID uint64) []byte {
	body := make([]byte, 32)
	binary.LittleEndian.PutUint32(body[:4], constructorRPCResult)
	binary.LittleEndian.PutUint64(body[4:12], requestID)
	binary.LittleEndian.PutUint32(body[12:16], constructorPong)
	binary.LittleEndian.PutUint64(body[16:24], 1)
	binary.LittleEndian.PutUint64(body[24:32], 2)
	return body
}

func serviceContainer(messages ...[]byte) []byte {
	length := 8
	for _, message := range messages {
		length += 16 + len(message)
	}
	body := make([]byte, length)
	binary.LittleEndian.PutUint32(body[:4], constructorMessageContainer)
	binary.LittleEndian.PutUint32(body[4:8], uint32(len(messages)))
	offset := 8
	for index, message := range messages {
		binary.LittleEndian.PutUint64(body[offset:offset+8], uint64(index+1)*4)
		binary.LittleEndian.PutUint32(body[offset+8:offset+12], uint32(index*2))
		binary.LittleEndian.PutUint32(body[offset+12:offset+16], uint32(len(message)))
		copy(body[offset+16:], message)
		offset += 16 + len(message)
	}
	return body
}

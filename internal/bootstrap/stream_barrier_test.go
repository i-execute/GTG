package bootstrap

import (
	"context"
	"encoding/binary"
	"net"
	"testing"
	"time"
)

func TestStreamControlBarrierResealsQueuedWithNewSaltAndRecordsDiag(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	key := make([]byte, 256)
	for i := range key {
		key[i] = byte(i + 7)
	}
	clientBox, err := newPacketBox(key)
	if err != nil {
		t.Fatal(err)
	}
	serverBox, err := newPacketBox(key)
	if err != nil {
		t.Fatal(err)
	}
	defer serverBox.destroy()

	initialSalt := [8]byte{1, 1, 1, 1, 1, 1, 1, 1}
	updatedSalt := [8]byte{9, 9, 9, 9, 9, 9, 9, 9}
	session := &EncryptedSession{
		connection: &Connection{connection: clientConn, transport: Intermediate},
		box:        clientBox,
		salt:       initialSalt,
		sessionID:  [8]byte{0x10, 0x20, 0x30, 0x40, 0x50, 0x60, 0x70, 0x80},
		diag:       newDiagRing(),
	}
	defer session.Close()

	stream, err := session.StartStream(16)
	if err != nil {
		t.Fatal(err)
	}
	server := &Connection{connection: serverConn, transport: Intermediate}

	doneServer := make(chan error, 1)
	go func() {
		// 1. Read first request with initialSalt, respond with bad_server_salt(updatedSalt).
		req1, err := receiveRequest(server, serverBox)
		if err != nil {
			doneServer <- err
			return
		}
		if err := sendResponse(server, serverBox, req1.sessionID, serviceBadSalt(req1.messageID, binary.LittleEndian.Uint64(updatedSalt[:]))); err != nil {
			doneServer <- err
			return
		}
		// 2. Read retry request — must carry updatedSalt and valid rpc_result.
		for {
			packet, err := server.ReadPacket()
			if err != nil {
				doneServer <- err
				return
			}
			plain, err := serverBox.open(packet, false)
			clear(packet)
			if err != nil {
				doneServer <- err
				return
			}
			salt := [8]byte(plain[:8])
			msgID := binary.LittleEndian.Uint64(plain[16:24])
			length := int(binary.LittleEndian.Uint32(plain[28:32]))
			body := append([]byte(nil), plain[32:32+length]...)
			clear(plain)
			ctor := binary.LittleEndian.Uint32(body[:4])
			clear(body)
			if ctor == 0x62d6b459 {
				// msgs_ack must also already use updatedSalt!
				if salt != updatedSalt {
					doneServer <- ErrEncrypted
					return
				}
				continue
			}
			if salt != updatedSalt {
				doneServer <- ErrEncrypted
				return
			}
			if err := sendResponse(server, serverBox, req1.sessionID, serviceRPCResult(msgID)); err != nil {
				doneServer <- err
				return
			}
			doneServer <- nil
			return
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	body := make([]byte, 8)
	binary.LittleEndian.PutUint32(body[:4], 0x12345678)
	_, msgs, err := stream.Exchange(ctx, body)
	if err != nil {
		t.Fatalf("stream.Exchange failed: %v", err)
	}
	clearMessages(msgs)
	if err := <-doneServer; err != nil {
		t.Fatalf("server check failed: %v", err)
	}
	if session.Salt() != updatedSalt {
		t.Fatalf("salt not updated")
	}
	// Wait for writeLoop to finish recording post-write diag entries before snapshotting.
	stream.Close()
	diag := session.DiagSnapshot()
	if len(diag) < 3 {
		t.Fatalf("expected >= 3 diag entries, got %d", len(diag))
	}
	sawFramed := false
	sawSaltGenBump := false
	for _, d := range diag {
		if d.Direction == "out" && d.FramedLen == d.CipherLen+4 {
			sawFramed = true
		}
		if d.Direction == "out" && d.SaltGen >= 1 {
			sawSaltGenBump = true
		}
	}
	if !sawFramed || !sawSaltGenBump {
		t.Fatalf("diag missing post-framing length or saltGen bump: %+v", diag)
	}
}

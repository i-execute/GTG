package bootstrap

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestFramedTransportErrors(t *testing.T) {
	for _, transport := range []Transport{Abridged, Intermediate, PaddedIntermediate} {
		for _, code := range []int32{-403, -404, -429, -444} {
			for pad := 0; pad <= 15; pad++ {
				if transport != PaddedIntermediate && pad != 0 {
					continue
				}
				t.Run(fmt.Sprintf("%d/%d/%d", transport, code, pad), func(t *testing.T) {
					body := make([]byte, 4)
					binary.LittleEndian.PutUint32(body, uint32(code))
					frame := frameBytes(body, pad)
					if transport == Abridged {
						frame = append([]byte{1}, body...)
					}
					x := &Connection{connection: newScriptedFrameConn(frame), transport: transport}
					_, err := x.ReadPacket()
					var status *TransportError
					if !errors.As(err, &status) || status.Code != code {
						t.Fatalf("transport error was swallowed: %v", err)
					}
				})
			}
		}
	}
}

func TestQuickACKsAreNotTransportErrors(t *testing.T) {
	for _, transport := range []Transport{Abridged, Intermediate, PaddedIntermediate} {
		var frame []byte
		switch transport {
		case Abridged:
			frame = []byte{0x80, 0, 0, 1}
		case Intermediate:
			frame = []byte{1, 0, 0, 0x80}
		case PaddedIntermediate:
			frame = frameBytes([]byte{0xff, 0xff, 0xff, 0xff, 1, 0, 0, 0x80}, 8)
		}
		x := &Connection{connection: newScriptedFrameConn(frame), transport: transport}
		if _, err := x.ReadPacket(); err != nil {
			t.Fatalf("quick ACK mistaken for error: %v", err)
		}
	}
}

func TestTransportStatusEndsContinuousReceiver(t *testing.T) {
	body := make([]byte, 4)
	code := int32(-404)
	binary.LittleEndian.PutUint32(body, uint32(code))
	box, err := newPacketBox(bytes.Repeat([]byte{1}, 256))
	if err != nil {
		t.Fatal(err)
	}
	x := &EncryptedSession{connection: &Connection{connection: newScriptedFrameConn(frameBytes(body, 0)), transport: Intermediate}, box: box}
	stream, err := x.StartStream(1)
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, err = stream.Next(ctx)
	var status *TransportError
	if !errors.As(err, &status) || status.Code != -404 {
		t.Fatal("transport status became a receive timeout", err)
	}
}

func TestEncryptedPaddedReceiveAcceptsAllTransportPadding(t *testing.T) {
	box, err := newPacketBox(bytes.Repeat([]byte{1}, 256))
	if err != nil {
		t.Fatal(err)
	}
	defer box.destroy()
	plain := make([]byte, 36)
	messageID := serviceResponseID()
	binary.LittleEndian.PutUint64(plain[16:24], messageID)
	binary.LittleEndian.PutUint32(plain[28:32], 4)
	binary.LittleEndian.PutUint32(plain[32:], 0x997275b5) // boolTrue
	packet, err := box.seal(plain, false)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(packet)
	for pad := 0; pad <= 15; pad++ {
		x := &EncryptedSession{connection: &Connection{connection: newScriptedFrameConn(frameBytes(packet, pad)), transport: PaddedIntermediate}, box: box}
		frame, err := x.readFrame()
		if err != nil || frame.id != messageID || len(frame.messages) != 1 || !bytes.Equal(frame.messages[0].body, plain[32:]) {
			t.Fatalf("pad=%d: encrypted packet rejected: %v", pad, err)
		}
		clearIncoming(frame.messages)
	}
}

func TestPlainPaddedReceiveAcceptsAllTransportPadding(t *testing.T) {
	body := []byte{0xb5, 0x75, 0x72, 0x99}
	packet := encodePlain(7, body)
	for pad := 0; pad <= 15; pad++ {
		x := &Connection{connection: newScriptedFrameConn(frameBytes(packet, pad)), transport: PaddedIntermediate}
		incoming, err := x.ReadPacket()
		if err != nil {
			t.Fatal(err)
		}
		incoming = plainTransportPacket(incoming, x.transport)
		id, decoded, err := decodePlain(incoming)
		if err != nil || id != 7 || !bytes.Equal(decoded, body) {
			t.Fatalf("pad=%d: plain handshake packet rejected: %v", pad, err)
		}
		clear(incoming)
	}
}

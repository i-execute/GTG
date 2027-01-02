package bootstrap

import (
	"encoding/binary"
	"errors"
	"sync"

	"github.com/i-execute/GTG/core"
)

var ErrPacket = errors.New("gtg: MTProto 2 packet rejected")

// packetBox adapts the tested MTProto 2 core to transport envelopes. Core's
// scratch state is mutable; serialize short crypto operations, never socket I/O.
type packetBox struct {
	mu     sync.Mutex
	crypto *core.MTProto
}

func newPacketBox(auth []byte) (*packetBox, error) {
	crypto, err := core.NewMTProto(auth)
	if err != nil {
		return nil, ErrPacket
	}
	return &packetBox{crypto: crypto}, nil
}

func (x *packetBox) destroy() {
	if x == nil {
		return
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.crypto != nil {
		x.crypto.Destroy()
		x.crypto = nil
	}
}

func (x *packetBox) seal(payload []byte, toServer bool) ([]byte, error) {
	if x == nil || len(payload) < 32 || len(payload) > 1<<20 {
		return nil, ErrPacket
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.crypto == nil {
		return nil, ErrPacket
	}
	direction := core.ServerToClient
	if toServer {
		direction = core.ClientToServer
	}
	packet := borrowBytes(24 + len(payload) + 1024)[:24+len(payload)]
	copy(packet[24:], payload)
	sealed, err := x.crypto.SealInPlace(packet, direction)
	if err != nil {
		releaseBytes(packet)
		return nil, ErrPacket
	}
	return sealed, nil
}

func (x *packetBox) open(packet []byte, fromServer bool) ([]byte, error) {
	if x == nil || len(packet) < 40 || len(packet) > 24+(1<<20)+1024 {
		return nil, ErrPacket
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.crypto == nil {
		return nil, ErrPacket
	}
	direction := core.ClientToServer
	if fromServer {
		direction = core.ServerToClient
	}
	owned := borrowBytes(len(packet))
	copy(owned, packet)
	plain, err := x.crypto.OpenInPlace(owned, direction)
	if err != nil || len(plain) < 32 {
		releaseBytes(owned)
		return nil, ErrPacket
	}
	length := int(binary.LittleEndian.Uint32(plain[28:32]))
	if length < 4 || length&3 != 0 || length > len(plain)-32 {
		releaseBytes(owned)
		return nil, ErrPacket
	}
	padding := len(plain) - 32 - length
	if padding < 12 || padding > 1024 {
		releaseBytes(owned)
		return nil, ErrPacket
	}
	return plain, nil
}

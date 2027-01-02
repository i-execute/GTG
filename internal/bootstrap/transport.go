package bootstrap

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/i-execute/GTG/core"
)

type Transport uint8

const (
	Abridged Transport = iota
	Intermediate
	PaddedIntermediate
)

var ErrTransport = errors.New("gtg: bootstrap transport rejected")

// TransportError retains the signed server status from a framed four-byte
// transport error. It is not an RPC error and contains no FloodWait duration.
type TransportError struct{ Code int32 }

func (e *TransportError) Error() string { return fmt.Sprintf("gtg: transport status %d", e.Code) }

func framedTransportError(packet []byte, padded bool) error {
	// Padded transport errors may have 0–15 padding bytes. Padded quick ACKs
	// have the reserved -1 marker, not a transport status. Bare intermediate
	// and abridged quick ACKs are recognized before this function is called.
	if len(packet) < 4 || (!padded && len(packet) != 4) || (padded && len(packet) > 19) {
		return nil
	}
	code := int32(binary.LittleEndian.Uint32(packet))
	if code < 0 && code != -1 {
		return &TransportError{Code: code}
	}
	return nil
}

type Connection struct {
	connection  net.Conn
	transport   Transport
	box         *core.Obfuscation
	records     bool
	source      io.Reader
	writeMu     sync.Mutex
	header      [4]byte
	parts       [2][]byte
	pending     net.Buffers
	packetCheck atomic.Pointer[packetCheck]
}

type packetCheck func([]byte) error

func Dial(ctx context.Context, address string, transport Transport) (*Connection, error) {
	dialer := net.Dialer{Timeout: 10 * time.Second}
	connection, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}
	result := &Connection{
		connection: connection,
		transport:  transport,
	}
	if err := result.writeOpening(); err != nil {
		_ = connection.Close()
		return nil, err
	}
	return result, nil
}

func (x *Connection) Close() error {
	if x == nil || x.connection == nil {
		return nil
	}
	err := x.connection.Close()
	if x.box != nil {
		x.box.Destroy()
		x.box = nil
	}
	return err
}

func (x *Connection) SetDeadline(deadline time.Time) error {
	if x == nil || x.connection == nil {
		return ErrTransport
	}
	return x.connection.SetDeadline(deadline)
}

func (x *Connection) WritePacket(packet []byte) error {
	_, err := x.WritePacketTracked(packet)
	return err
}

// WritePacketTracked frames and writes packet, returning the exact byte count
// handed to the underlying socket after transport framing and obfuscation.
func (x *Connection) WritePacketTracked(packet []byte) (int, error) {
	if x == nil || x.connection == nil || len(packet) == 0 || len(packet) > 1<<20 || len(packet)&3 != 0 {
		return 0, ErrTransport
	}
	if check := x.packetCheck.Load(); check != nil {
		if err := (*check)(packet); err != nil {
			return 0, err
		}
	}
	x.writeMu.Lock()
	defer x.writeMu.Unlock()
	if x.box != nil {
		framed, err := encodeTransport(x.transport, packet, time.Now())
		if err != nil {
			return 0, err
		}
		sealed := borrowBytes(len(framed))
		if err := x.box.Encrypt(sealed, framed); err != nil {
			releaseBytes(framed)
			releaseBytes(sealed)
			return 0, ErrTransport
		}
		releaseBytes(framed)
		outbound := sealed
		if x.records {
			outbound = frameAppData(sealed)
			releaseBytes(sealed)
		}
		n, err := writeAllCount(x.connection, outbound)
		releaseBytes(outbound)
		return n, err
	}
	switch x.transport {
	case Abridged:
		return x.writeAbridged(packet)
	case Intermediate:
		return x.writeIntermediate(packet, false)
	case PaddedIntermediate:
		return x.writeIntermediate(packet, true)
	default:
		return 0, ErrTransport
	}
}

func (x *Connection) WritePacketsTracked(packets [][]byte) ([]int, error) {
	if x == nil || x.connection == nil || len(packets) == 0 {
		return nil, ErrTransport
	}
	if len(packets) == 1 {
		count, err := x.WritePacketTracked(packets[0])
		return []int{count}, err
	}
	counts := make([]int, len(packets))
	for _, packet := range packets {
		if len(packet) == 0 || len(packet) > 1<<20 || len(packet)&3 != 0 {
			return nil, ErrTransport
		}
		if check := x.packetCheck.Load(); check != nil {
			if err := (*check)(packet); err != nil {
				return nil, err
			}
		}
	}
	x.writeMu.Lock()
	defer x.writeMu.Unlock()
	if x.box != nil {
		total := 0
		joined := borrowBytes(8192)[:0]
		for index, packet := range packets {
			framed, err := encodeTransport(x.transport, packet, time.Now())
			if err != nil {
				releaseBytes(joined)
				return nil, err
			}
			counts[index] = len(framed)
			if len(joined)+len(framed) > cap(joined) {
				grown := borrowBytes(2 * (len(joined) + len(framed)))
				grown = grown[:copy(grown, joined)]
				releaseBytes(joined)
				joined = grown
			}
			joined = append(joined, framed...)
			releaseBytes(framed)
			total += counts[index]
		}
		sealed := borrowBytes(len(joined))
		if err := x.box.Encrypt(sealed, joined); err != nil {
			releaseBytes(joined)
			releaseBytes(sealed)
			return nil, ErrTransport
		}
		releaseBytes(joined)
		outbound := sealed
		if x.records {
			outbound = frameAppData(sealed)
			releaseBytes(sealed)
		}
		_, err := writeAllCount(x.connection, outbound)
		releaseBytes(outbound)
		return counts, err
	}
	if x.transport == PaddedIntermediate {
		for index, packet := range packets {
			count, err := x.writeIntermediate(packet, true)
			counts[index] = count
			if err != nil {
				return counts, err
			}
		}
		return counts, nil
	}
	parts := make(net.Buffers, 0, 2*len(packets))
	headers := make([][4]byte, len(packets))
	for index, packet := range packets {
		var headerLen int
		switch x.transport {
		case Abridged:
			words := len(packet) >> 2
			if words >= 1<<24 {
				return nil, ErrTransport
			}
			if words < 0x7f {
				headers[index][0] = byte(words)
				headerLen = 1
			} else {
				headers[index] = [4]byte{0x7f, byte(words), byte(words >> 8), byte(words >> 16)}
				headerLen = 4
			}
		case Intermediate:
			binary.LittleEndian.PutUint32(headers[index][:], uint32(len(packet)))
			headerLen = 4
		default:
			return nil, ErrTransport
		}
		parts = append(parts, headers[index][:headerLen], packet)
		counts[index] = headerLen + len(packet)
	}
	var written int64
	var err error
	if tcp, ok := x.connection.(*net.TCPConn); ok {
		written, err = parts.WriteTo(tcp)
	} else {
		for _, part := range parts {
			count, partErr := writeAllCount(x.connection, part)
			written += int64(count)
			if partErr != nil {
				err = partErr
				break
			}
		}
	}
	if written != int64(sumCounts(counts)) {
		if err == nil {
			err = ErrTransport
		}
		for i, length := range counts {
			n := min(int64(length), written)
			counts[i] = int(n)
			written -= n
		}
	}
	return counts, err
}

func sumCounts(counts []int) int {
	total := 0
	for _, count := range counts {
		total += count
	}
	return total
}

func (x *Connection) ReadPacket() ([]byte, error) {
	if x == nil || x.connection == nil {
		return nil, ErrTransport
	}
	switch x.transport {
	case Abridged:
		return x.readAbridged()
	case Intermediate, PaddedIntermediate:
		return x.readIntermediate()
	default:
		return nil, ErrTransport
	}
}

func (x *Connection) writeOpening() error {
	switch x.transport {
	case Abridged:
		return writeAll(x.connection, []byte{0xef})
	case Intermediate:
		var opening [4]byte
		binary.LittleEndian.PutUint32(opening[:], 0xeeeeeeee)
		return writeAll(x.connection, opening[:])
	case PaddedIntermediate:
		var opening [4]byte
		binary.LittleEndian.PutUint32(opening[:], 0xdddddddd)
		return writeAll(x.connection, opening[:])
	default:
		return ErrTransport
	}
}

// writeMu protects both the frame header and the writev descriptors.
func (x *Connection) writeFrame(headerLen int, payload []byte) (int, error) {
	header := x.header[:headerLen]
	if tcp, ok := x.connection.(*net.TCPConn); ok {
		x.parts[0], x.parts[1] = header, payload
		x.pending = x.parts[:]
		n, err := x.pending.WriteTo(tcp)
		clear(x.parts[:])
		x.pending = nil
		return int(n), err
	}
	n, err := writeAllCount(x.connection, header)
	if err != nil {
		return n, err
	}
	m, err := writeAllCount(x.connection, payload)
	return n + m, err
}

func (x *Connection) writeAbridged(packet []byte) (int, error) {
	words := len(packet) >> 2
	if words >= 1<<24 {
		return 0, ErrTransport
	}
	var hdrLen int
	if words < 0x7f {
		hdrLen = 1
		x.header[0] = byte(words)
	} else {
		hdrLen = 4
		x.header = [4]byte{0x7f, byte(words), byte(words >> 8), byte(words >> 16)}
	}
	return x.writeFrame(hdrLen, packet)
}

func padTransportPacket(packet []byte, pad int) ([]byte, bool, error) {
	if pad <= 0 {
		return packet, false, nil
	}
	if pad > 3 {
		return nil, false, ErrTransport
	}
	body := borrowBytes(len(packet) + pad)
	copy(body, packet)
	if _, err := io.ReadFull(rand.Reader, body[len(packet):]); err != nil {
		releaseBytes(body)
		return nil, false, err
	}
	return body, true, nil
}

func (x *Connection) writeIntermediate(packet []byte, padded bool) (int, error) {
	pad := 0
	if padded {
		pad = int(time.Now().UnixNano() % 4)
	}
	body, owned, err := padTransportPacket(packet, pad)
	if err != nil {
		return 0, err
	}
	if owned {
		defer releaseBytes(body)
	}
	if len(body) == 0 || len(body) > 1<<20 {
		return 0, ErrTransport
	}
	binary.LittleEndian.PutUint32(x.header[:], uint32(len(body)))
	return x.writeFrame(4, body)
}

func (x *Connection) readAbridged() ([]byte, error) {
	var first [1]byte
	if _, err := io.ReadFull(x.src(), first[:]); err != nil {
		return nil, err
	}
	words := int(first[0])
	if words&0x80 != 0 {
		// Abridged quick ACK tokens are byte-swapped and have the first MSB set.
		ack := make([]byte, 4)
		ack[0] = first[0]
		if _, err := io.ReadFull(x.src(), ack[1:]); err != nil {
			clear(ack)
			return nil, err
		}
		return ack, nil
	}
	if words == 0x7f {
		var length [3]byte
		if _, err := io.ReadFull(x.src(), length[:]); err != nil {
			return nil, err
		}
		words = int(length[0]) | int(length[1])<<8 | int(length[2])<<16
	}
	if words == 0 || words > 1<<18 {
		return nil, ErrTransport
	}
	packet := borrowBytes(words * 4)
	if _, err := io.ReadFull(x.src(), packet); err != nil {
		releaseBytes(packet)
		return nil, err
	}
	if err := framedTransportError(packet, false); err != nil {
		releaseBytes(packet)
		return nil, err
	}
	return packet, nil
}

func (x *Connection) readIntermediate() ([]byte, error) {
	var header [4]byte
	if _, err := io.ReadFull(x.src(), header[:]); err != nil {
		return nil, err
	}
	value := binary.LittleEndian.Uint32(header[:])
	if value&0x80000000 != 0 {
		return append([]byte(nil), header[:]...), nil
	}
	length := int(value)
	if length == 0 || length > 1<<20 {
		return nil, ErrTransport
	}
	packet := borrowBytes(length)
	if _, err := io.ReadFull(x.src(), packet); err != nil {
		releaseBytes(packet)
		return nil, err
	}
	if err := framedTransportError(packet, x.transport == PaddedIntermediate); err != nil {
		releaseBytes(packet)
		return nil, err
	}
	if pad := length % 4; pad > 0 {
		if x.transport == Intermediate {
			releaseBytes(packet)
			return nil, ErrTransport
		}
		clear(packet[length-pad:])
		packet = packet[:length-pad]
	}
	return packet, nil
}

// The encrypted envelope is 24 bytes followed by a multiple of 16 bytes.
// Padded-intermediate framing can append up to 15 unauthenticated transport
// bytes. readIntermediate removes byte misalignment; remove the remaining
// aligned transport padding before the authenticated crypto decoder sees it.
func encryptedTransportPacket(packet []byte, transport Transport) []byte {
	if transport == PaddedIntermediate && len(packet) >= 40 {
		padding := (len(packet) - 24) & 15
		clear(packet[len(packet)-padding:])
		return packet[:len(packet)-padding]
	}
	return packet
}

func plainTransportPacket(packet []byte, transport Transport) []byte {
	if transport == PaddedIntermediate && len(packet) >= 20 && binary.LittleEndian.Uint64(packet[:8]) == 0 {
		length := int64(binary.LittleEndian.Uint32(packet[16:20]))
		end := 20 + length
		if length >= 4 && length&3 == 0 && end <= int64(len(packet)) && int64(len(packet))-end <= 15 {
			clear(packet[end:])
			return packet[:end]
		}
	}
	return packet
}

func writeAll(writer io.Writer, data []byte) error {
	_, err := writeAllCount(writer, data)
	return err
}

func writeAllCount(writer io.Writer, data []byte) (int, error) {
	total := 0
	for len(data) != 0 {
		count, err := writer.Write(data)
		if count < 0 || count > len(data) {
			return total, ErrTransport
		}
		total += count
		if err != nil {
			return total, err
		}
		if count == 0 {
			return total, ErrTransport
		}
		data = data[count:]
	}
	return total, nil
}

func (x *Connection) src() io.Reader {
	if x.source != nil {
		return x.source
	}
	return x.connection
}

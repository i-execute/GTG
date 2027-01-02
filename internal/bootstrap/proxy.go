package bootstrap

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"time"

	"github.com/i-execute/GTG/core"
)

var ErrProxy = errors.New("gtg: proxy connection rejected")

type ProxyOptions struct {
	Address string
	Secret  []byte
	DC      int
	Padded  bool
}

const (
	fakeTLSMaxRecord = 1 << 14
	maxPlainChunk    = 1 << 14
)

func DialProxy(ctx context.Context, opts ProxyOptions) (*Connection, error) {
	if opts.Address == "" || opts.DC == 0 || opts.DC > 1<<15 || opts.DC < -1<<15 {
		return nil, ErrProxy
	}
	kind, _, err := core.ParseProxySecret(opts.Secret)
	if err != nil {
		return nil, ErrProxy
	}
	transport := Intermediate
	padded := opts.Padded || kind == core.ProxySecretDD
	if padded {
		transport = PaddedIntermediate
	}
	dialer := net.Dialer{Timeout: 10 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", opts.Address)
	if err != nil {
		return nil, err
	}
	fail := func(cause error) (*Connection, error) {
		_ = conn.Close()
		if cause == nil {
			cause = ErrProxy
		}
		return nil, cause
	}
	records := kind == core.ProxySecretEE
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetReadDeadline(deadline)
		_ = conn.SetWriteDeadline(deadline)
	}
	if records {
		if err := conn.SetReadDeadline(time.Now().Add(15 * time.Second)); err != nil {
			return fail(err)
		}
		if err := fakeTLSClientHandshake(conn, opts.Secret, time.Now()); err != nil {
			return fail(err)
		}
		_ = conn.SetReadDeadline(time.Time{})
	}
	tag := [4]byte{0xee, 0xee, 0xee, 0xee}
	if padded || records {
		tag = [4]byte{0xdd, 0xdd, 0xdd, 0xdd}
	}
	init, box, err := core.NewObfuscatedInit(int32(opts.DC), tag, opts.Secret)
	if err != nil {
		return fail(err)
	}
	payload := init
	if records {
		payload = frameAppData(init)
	}
	if err := writeAll(conn, payload); err != nil {
		box.Destroy()
		return fail(err)
	}
	return &Connection{connection: conn, transport: transport, box: box, records: records, source: newDecryptReader(conn, box, records)}, nil
}

func DialProxyExistingAuth(ctx context.Context, endpoint string, transport Transport, authKey []byte, serverSalt [8]byte, timeOffset int64, opts ProxyOptions) (*EncryptedSession, error) {
	if transport != Intermediate && transport != PaddedIntermediate {
		return nil, ErrProxy
	}
	connection, err := DialProxy(ctx, opts)
	if err != nil {
		return nil, err
	}
	return DialEncrypted(ctx, AuthResult{AuthKey: authKey, ServerSalt: serverSalt, TimeOffset: timeOffset, Endpoint: endpoint, Transport: connection.transport, connection: connection})
}

func encodeTransport(transport Transport, packet []byte, now time.Time) ([]byte, error) {
	switch transport {
	case Intermediate:
		return encodeIntermediate(packet, false, now), nil
	case PaddedIntermediate:
		return encodeIntermediate(packet, true, now), nil
	case Abridged:
		if len(packet)&3 != 0 || len(packet) == 0 {
			return nil, ErrTransport
		}
		words := uint32(len(packet)) >> 2
		var framed []byte
		if words < 0x7f {
			framed = borrowBytes(1 + len(packet))[:0]
			framed = append(framed, byte(words))
		} else if words < 1<<24 {
			framed = borrowBytes(4 + len(packet))[:0]
			framed = append(framed, 0x7f, byte(words), byte(words>>8), byte(words>>16))
		} else {
			return nil, ErrTransport
		}
		framed = append(framed, packet...)
		return framed, nil
	default:
		return nil, ErrTransport
	}
}

func encodeIntermediate(packet []byte, padded bool, now time.Time) []byte {
	pad := 0
	if padded {
		pad = int(now.UnixNano() % 4)
	}
	return encodeIntermediateWithPad(packet, pad)
}

func encodeIntermediateWithPad(packet []byte, pad int) []byte {
	frame := borrowBytes(4 + len(packet) + pad)
	binary.LittleEndian.PutUint32(frame[:4], uint32(len(packet)+pad))
	copy(frame[4:], packet)
	if pad > 0 {
		if _, err := io.ReadFull(rand.Reader, frame[4+len(packet):]); err != nil {
			pad = 0
			binary.LittleEndian.PutUint32(frame[:4], uint32(len(packet)))
		}
	}
	return frame[:4+len(packet)+pad]
}

func frameAppData(payload []byte) []byte {
	out := borrowBytes(5 + len(payload) + 8)[:0]
	for len(payload) > 0 {
		chunk := payload
		if len(chunk) > fakeTLSMaxRecord-5 {
			chunk = payload[:fakeTLSMaxRecord-5]
		}
		payload = payload[len(chunk):]
		header := [5]byte{0x17, 0x03, 0x03, 0x00, 0x00}
		binary.BigEndian.PutUint16(header[3:5], uint16(len(chunk)))
		out = append(out, header[:]...)
		out = append(out, chunk...)
	}
	return out
}

func readAppDataRecord(conn io.Reader) ([]byte, error) {
	header := make([]byte, 5)
	if _, err := io.ReadFull(conn, header); err != nil {
		return nil, err
	}
	version := binary.BigEndian.Uint16(header[1:3])
	length := int(binary.BigEndian.Uint16(header[3:5]))
	if version != 0x0303 || length == 0 || length > fakeTLSMaxRecord {
		return nil, ErrProxy
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(conn, payload); err != nil {
		clear(payload)
		return nil, err
	}
	return append(header, payload...), nil
}

type decryptReader struct {
	connection net.Conn
	box        *core.Obfuscation
	records    bool
	buffer     []byte
}

func newDecryptReader(connection net.Conn, box *core.Obfuscation, records bool) *decryptReader {
	return &decryptReader{connection: connection, box: box, records: records}
}

func (r *decryptReader) Read(p []byte) (int, error) {
	for len(r.buffer) == 0 {
		payload, err := r.readPayload()
		if err != nil {
			return 0, err
		}
		if len(payload) == 0 {
			continue
		}
		buffer := make([]byte, len(payload))
		if err := r.box.Decrypt(buffer, payload); err != nil {
			clear(buffer)
			return 0, ErrProxy
		}
		r.buffer = buffer
	}
	n := copy(p, r.buffer)
	r.buffer = r.buffer[n:]
	if len(r.buffer) == 0 {
		r.buffer = nil
	}
	return n, nil
}

func (r *decryptReader) readPayload() ([]byte, error) {
	if !r.records {
		buffer := make([]byte, maxPlainChunk)
		n, err := r.connection.Read(buffer)
		if n <= 0 {
			if err != nil {
				clear(buffer)
				return nil, err
			}
			clear(buffer)
			return nil, ErrProxy
		}
		return buffer[:n], nil
	}
	for {
		record, err := readAppDataRecord(r.connection)
		if err != nil {
			return nil, err
		}
		if record[0] == 0x17 {
			return record[5:], nil
		}
		clear(record)
	}
}

func buildFakeTLSClientHello(host string, secret []byte, now time.Time) ([]byte, [32]byte, error) {
	var random [32]byte
	var clientRandom [32]byte
	if _, err := rand.Read(random[:28]); err != nil {
		return nil, clientRandom, ErrProxy
	}
	binary.LittleEndian.PutUint32(random[28:], uint32(now.Unix()))
	sessionID := make([]byte, 32)
	keyShare := make([]byte, 32)
	if _, err := rand.Read(sessionID); err != nil {
		return nil, clientRandom, ErrProxy
	}
	if _, err := rand.Read(keyShare); err != nil {
		return nil, clientRandom, ErrProxy
	}
	extensions := &bytes.Buffer{}
	writeExtension := func(extType uint16, data []byte) bool {
		header := [4]byte{}
		binary.BigEndian.PutUint16(header[:2], extType)
		binary.BigEndian.PutUint16(header[2:4], uint16(len(data)))
		if _, err := extensions.Write(header[:]); err != nil {
			return false
		}
		_, err := extensions.Write(data)
		return err == nil
	}
	name := []byte(host)
	nameEntry := make([]byte, 3+len(name))
	nameEntry[0] = 0x00
	binary.BigEndian.PutUint16(nameEntry[1:3], uint16(len(name)))
	copy(nameEntry[3:], name)
	sniList := make([]byte, 2+len(nameEntry))
	binary.BigEndian.PutUint16(sniList[:2], uint16(len(nameEntry)))
	copy(sniList[2:], nameEntry)
	if !writeExtension(0x0000, sniList) ||
		!writeExtension(0x000a, []byte{0x00, 0x02, 0x00, 0x1d}) ||
		!writeExtension(0x000d, []byte{0x00, 0x06, 0x04, 0x01, 0x05, 0x03, 0x08, 0x04}) ||
		!writeExtension(0x002b, []byte{0x04, 0x03, 0x04, 0x03, 0x03}) {
		clear(sessionID)
		clear(keyShare)
		return nil, clientRandom, ErrProxy
	}
	share := make([]byte, 36)
	binary.BigEndian.PutUint16(share[:2], 0x001d)
	binary.BigEndian.PutUint16(share[2:4], 0x0020)
	copy(share[4:], keyShare)
	keyShareList := make([]byte, 2+len(share))
	binary.BigEndian.PutUint16(keyShareList[:2], uint16(len(share)))
	copy(keyShareList[2:], share)
	if !writeExtension(0x0033, keyShareList) {
		clear(sessionID)
		clear(keyShare)
		return nil, clientRandom, ErrProxy
	}
	body := &bytes.Buffer{}
	body.Write([]byte{0x03, 0x03})
	body.Write(random[:])
	body.WriteByte(byte(len(sessionID)))
	body.Write(sessionID)
	ciphers := []byte{0x13, 0x01, 0x13, 0x02, 0x13, 0x03, 0xc0, 0x2f, 0xc0, 0x30}
	var cipherLength [2]byte
	binary.BigEndian.PutUint16(cipherLength[:], uint16(len(ciphers)))
	body.Write(cipherLength[:])
	body.Write(ciphers)
	body.WriteByte(0x01)
	body.WriteByte(0x00)
	var extensionsLength [2]byte
	binary.BigEndian.PutUint16(extensionsLength[:], uint16(extensions.Len()))
	body.Write(extensionsLength[:])
	_, _ = extensions.WriteTo(body)
	handshake := &bytes.Buffer{}
	handshake.WriteByte(0x01)
	bodyLength := body.Len()
	handshake.Write([]byte{byte(bodyLength >> 16), byte(bodyLength >> 8), byte(bodyLength)})
	_, _ = body.WriteTo(handshake)
	record := make([]byte, 5, 5+handshake.Len())
	record[0] = 0x16
	record[1] = 0x03
	record[2] = 0x01
	binary.BigEndian.PutUint16(record[3:5], uint16(handshake.Len()))
	record = append(record, handshake.Bytes()...)
	digest, err := core.FakeTLSClientDigest(secret, record, 11, uint32(now.Unix()))
	if err != nil {
		clear(sessionID)
		clear(keyShare)
		return nil, clientRandom, ErrProxy
	}
	copy(record[11:43], digest[:])
	clientRandom = digest
	clear(sessionID)
	clear(keyShare)
	clear(random[:])
	return record, clientRandom, nil
}

func fakeTLSClientHandshake(conn net.Conn, secret []byte, now time.Time) error {
	host, err := core.FakeTLSDomain(secret)
	if err != nil {
		return ErrProxy
	}
	record, clientRandom, err := buildFakeTLSClientHello(string(host), secret, now)
	if err != nil {
		return err
	}
	defer func() { clear(clientRandom[:]) }()
	if _, err := conn.Write(record); err != nil {
		clear(record)
		return ErrProxy
	}
	clear(record)
	expectedTypes := []byte{0x16, 0x14, 0x17}
	response := make([]byte, 0, 8192)
	for _, expected := range expectedTypes {
		part, err := readAppDataRecord(conn)
		if err != nil || part[0] != expected {
			if part != nil {
				clear(part)
			}
			return ErrProxy
		}
		response = append(response, part...)
	}
	if len(response) < 43 {
		clear(response)
		return ErrProxy
	}
	err = core.VerifyFakeTLSServerDigest(secret, clientRandom[:], response, 11, response[11:43])
	clear(response)
	if err != nil {
		return ErrProxy
	}
	return nil
}

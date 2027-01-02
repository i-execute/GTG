package bootstrap

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/i-execute/GTG/core"
)

var ErrWS = errors.New("gtg: websocket transport rejected")

var ErrWSPadded = errors.New("gtg: padded intermediate is not supported on websocket: the /apiws gateway resets the stream; use intermediate or abridged")

type wsCloseError struct {
	code uint16
}

func (e wsCloseError) Error() string {
	return fmt.Sprintf("gtg: websocket closed by server (close code %d)", e.code)
}

func (e wsCloseError) Unwrap() error {
	return io.EOF
}

const (
	wsMaxMessage = 1 << 21
	wsMaxFrame   = 1 << 21
	wsGUID       = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

	wsText         = 0x1
	wsBinary       = 0x2
	wsContinuation = 0x0
	wsClose        = 0x8
	wsPing         = 0x9
	wsPong         = 0xA
)

var wsDCHosts = map[int]string{
	1: "pluto.web.telegram.org",
	2: "venus.web.telegram.org",
	3: "aurora.web.telegram.org",
	4: "vesta.web.telegram.org",
	5: "flora.web.telegram.org",
}

func wsTagFor(transport Transport) ([4]byte, bool) {
	switch transport {
	case Abridged:
		return [4]byte{0xef, 0xef, 0xef, 0xef}, true
	case Intermediate:
		return [4]byte{0xee, 0xee, 0xee, 0xee}, true
	case PaddedIntermediate:
		return [4]byte{0xdd, 0xdd, 0xdd, 0xdd}, true
	default:
		return [4]byte{}, false
	}
}

type wsReadState struct {
	header [10]byte
	have   int
	body   []byte
	filled int
}
type wsConn struct {
	frame  wsReadState
	raw    net.Conn
	rmu    sync.Mutex
	wmu    sync.Mutex
	rbuf   []byte
	frag   []byte
	closed atomic.Bool
}

func (x *wsConn) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	x.rmu.Lock()
	defer x.rmu.Unlock()
	for len(x.rbuf) == 0 {
		if err := x.readMessage(); err != nil {
			return 0, err
		}
	}
	n := copy(p, x.rbuf)
	x.rbuf = x.rbuf[n:]
	if len(x.rbuf) == 0 {
		x.rbuf = nil
	}
	return n, nil
}

func (x *wsConn) Write(p []byte) (int, error) {
	return x.writeFrame(wsBinary, p)
}

func (x *wsConn) Close() error {
	if x == nil || x.raw == nil {
		return nil
	}
	if x.closed.CompareAndSwap(false, true) && x.wmu.TryLock() {
		if e := x.raw.SetWriteDeadline(time.Now().Add(100 * time.Millisecond)); e == nil {
			_, _ = x.writeFrameLocked(wsClose, []byte{0x03, 0xe8})
		}
		x.wmu.Unlock()
	}
	return x.raw.Close()
}

func (x *wsConn) LocalAddr() net.Addr                { return x.raw.LocalAddr() }
func (x *wsConn) RemoteAddr() net.Addr               { return x.raw.RemoteAddr() }
func (x *wsConn) SetDeadline(t time.Time) error      { return x.raw.SetDeadline(t) }
func (x *wsConn) SetReadDeadline(t time.Time) error  { return x.raw.SetReadDeadline(t) }
func (x *wsConn) SetWriteDeadline(t time.Time) error { return x.raw.SetWriteDeadline(t) }

func (x *wsConn) readMessage() error {
	for {
		fin, opcode, payload, err := x.readFrame()
		if err != nil {
			return err
		}
		switch {
		case opcode == wsClose:
			code := uint16(0)
			if len(payload) >= 2 {
				code = binary.BigEndian.Uint16(payload[:2])
			}
			clear(payload)
			_ = x.Close()
			return wsCloseError{code}
		case opcode == wsPing:
			if _, err := x.writeFrame(wsPong, payload); err != nil {
				clear(payload)
				return err
			}
			clear(payload)
		case opcode == wsPong:
			clear(payload)
		case opcode == wsText || opcode == wsBinary || opcode == wsContinuation:
			if opcode == wsContinuation {
				if x.frag == nil {
					clear(payload)
					return ErrWS
				}
				if len(payload) > wsMaxMessage-len(x.frag) {
					clear(payload)
					clear(x.frag)
					x.frag = nil
					return ErrWS
				}
				x.frag = append(x.frag, payload...)
				clear(payload)
				if fin {
					x.rbuf = x.frag
					x.frag = nil
					return nil
				}
				continue
			}
			if x.frag != nil {
				clear(payload)
				return ErrWS
			}
			if len(payload) > wsMaxMessage {
				clear(payload)
				return ErrWS
			}
			if !fin {
				x.frag = payload
				continue
			}
			x.rbuf = payload
			return nil
		default:
			clear(payload)
			return ErrWS
		}
	}
}

func (x *wsConn) fillFrame(p []byte, n *int) error {
	if *n == len(p) {
		return nil
	}
	m, err := io.ReadFull(x.raw, p[*n:])
	*n += m
	return err
}
func (x *wsConn) frameError(err error) (bool, byte, []byte, error) {
	var timed net.Error
	if !(errors.As(err, &timed) && timed.Timeout()) {
		clear(x.frame.body)
		x.frame = wsReadState{}
	}
	return false, 0, nil, err
}
func (x *wsConn) readFrame() (bool, byte, []byte, error) {
	f := &x.frame
	if f.have < 2 {
		if e := x.fillFrame(f.header[:2], &f.have); e != nil {
			return x.frameError(e)
		}
	}
	h := f.header[:]
	if h[0]&0x70 != 0 || h[1]&0x80 != 0 {
		return x.frameError(ErrWS)
	}
	fin := h[0]&0x80 != 0
	opcode := h[0] & 0x0f
	length := uint64(h[1] & 0x7f)
	switch length {
	case 126:
		if e := x.fillFrame(h[:4], &f.have); e != nil {
			return x.frameError(e)
		}
		length = uint64(binary.BigEndian.Uint16(h[2:4]))
	case 127:
		if e := x.fillFrame(h[:10], &f.have); e != nil {
			return x.frameError(e)
		}
		length = binary.BigEndian.Uint64(h[2:10])
	}
	if length > wsMaxFrame || (opcode >= 0x8 && (!fin || length > 125)) {
		return x.frameError(ErrWS)
	}
	if f.body == nil {
		f.body = make([]byte, int(length))
	}
	if e := x.fillFrame(f.body, &f.filled); e != nil {
		return x.frameError(e)
	}
	payload := f.body
	x.frame = wsReadState{}
	return fin, opcode, payload, nil
}

func (x *wsConn) writeFrame(opcode byte, payload []byte) (int, error) {
	x.wmu.Lock()
	defer x.wmu.Unlock()
	if x.closed.Load() {
		return 0, net.ErrClosed
	}
	return x.writeFrameLocked(opcode, payload)
}
func (x *wsConn) writeFrameLocked(opcode byte, payload []byte) (int, error) {
	if x.raw == nil {
		return 0, ErrWS
	}
	n := len(payload)
	prefix := 2
	if n > 65535 {
		prefix = 10
	} else if n > 125 {
		prefix = 4
	}
	if n > int(^uint(0)>>1)-prefix-4 {
		return 0, ErrWS
	}
	start := prefix + 4
	frame := make([]byte, start+n)
	frame[0] = 0x80 | opcode
	switch prefix {
	case 2:
		frame[1] = 0x80 | byte(n)
	case 4:
		frame[1] = 0x80 | 126
		binary.BigEndian.PutUint16(frame[2:4], uint16(n))
	case 10:
		frame[1] = 0x80 | 127
		binary.BigEndian.PutUint64(frame[2:10], uint64(n))
	}
	mask := frame[prefix:start]
	if _, e := rand.Read(mask); e != nil {
		clear(frame)
		return 0, e
	}
	dst := frame[start:]
	key := uint64(binary.LittleEndian.Uint32(mask))
	key |= key << 32
	in := payload
	for len(in) >= 8 {
		binary.LittleEndian.PutUint64(dst[:8], binary.LittleEndian.Uint64(in[:8])^key)
		in = in[8:]
		dst = dst[8:]
	}
	for i, v := range in {
		dst[i] = v ^ byte(key>>((i&3)*8))
	}
	sent, e := writeAllCount(x.raw, frame)
	clear(frame)
	if sent == len(frame) {
		return n, e
	}
	if sent > 0 {
		x.closed.Store(true)
		_ = x.raw.Close()
	}
	return 0, e
}

func wsAcceptKey(key string) string {
	digest := sha1.Sum([]byte(key + wsGUID))
	return base64.StdEncoding.EncodeToString(digest[:])
}

type bufferedWSConn struct {
	net.Conn
	reader *bufio.Reader
}

func (c *bufferedWSConn) Read(p []byte) (int, error) { return c.reader.Read(p) }

func wsHeaderToken(header http.Header, name, wanted string) bool {
	for _, line := range header.Values(name) {
		for token := range strings.SplitSeq(line, ",") {
			if strings.EqualFold(strings.TrimSpace(token), wanted) {
				return true
			}
		}
	}
	return false
}
func wsHandshake(ctx context.Context, raw net.Conn, host string) (result *wsConn, err error) {
	if raw == nil || ctx == nil {
		return nil, ErrWS
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	deadline := time.Now().Add(15 * time.Second)
	if value, ok := ctx.Deadline(); ok && value.Before(deadline) {
		deadline = value
	}
	if err := raw.SetDeadline(deadline); err != nil {
		return nil, err
	}
	interrupted := make(chan struct{})
	stop := context.AfterFunc(ctx, func() { _ = raw.SetDeadline(time.Now()); close(interrupted) })
	defer func() {
		if !stop() {
			<-interrupted
		}
		if cause := ctx.Err(); cause != nil {
			result = nil
			err = cause
			return
		}
		if err == nil {
			if resetErr := raw.SetDeadline(time.Time{}); resetErr != nil {
				result = nil
				err = resetErr
			}
		}
	}()
	key := make([]byte, 16)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	encoded := base64.StdEncoding.EncodeToString(key)
	clear(key)
	request := "GET /apiws HTTP/1.1\r\n" +
		"Host: " + host + "\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Key: " + encoded + "\r\n" +
		"Sec-WebSocket-Version: 13\r\n" +
		"Sec-WebSocket-Protocol: binary\r\n" +
		"Origin: https://web.telegram.org\r\n\r\n"
	if err := writeAll(raw, []byte(request)); err != nil {
		return nil, err
	}
	reader := bufio.NewReaderSize(raw, 8192)
	response, err := http.ReadResponse(reader, &http.Request{Method: "GET"})
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = raw.Close()
		}
		_ = response.Body.Close()
	}()
	if response.StatusCode != http.StatusSwitchingProtocols {
		return nil, ErrWS
	}
	if !wsHeaderToken(response.Header, "Connection", "upgrade") || !strings.EqualFold(response.Header.Get("Upgrade"), "websocket") {
		return nil, ErrWS
	}
	if response.Header.Get("Sec-WebSocket-Accept") != wsAcceptKey(encoded) {
		return nil, ErrWS
	}
	if response.Header.Get("Sec-WebSocket-Protocol") != "binary" {
		return nil, ErrWS
	}
	if reader.Buffered() > 0 {
		return &wsConn{raw: &bufferedWSConn{Conn: raw, reader: reader}}, nil
	}
	return &wsConn{raw: raw}, nil
}

func dialWSTLS(ctx context.Context, host, address string) (net.Conn, error) {
	dialer := tls.Dialer{
		NetDialer: &net.Dialer{Timeout: 10 * time.Second},
		Config:    &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12},
	}
	return dialer.DialContext(ctx, "tcp", address)
}

func DialWebSocket(ctx context.Context, dc int, transport Transport) (*Connection, error) {
	if transport == PaddedIntermediate {
		return nil, ErrWSPadded
	}
	if ctx == nil || dc == 0 {
		return nil, ErrWS
	}
	abs := dc
	if abs < 0 {
		abs = -abs
	}
	host, ok := wsDCHosts[abs]
	if !ok {
		return nil, ErrWS
	}
	tag, ok := wsTagFor(transport)
	if !ok {
		return nil, ErrWS
	}
	raw, err := dialWSTLS(ctx, host, host+":443")
	if err != nil {
		return nil, err
	}
	conn, err := wsHandshake(ctx, raw, host)
	if err != nil {
		_ = raw.Close()
		return nil, err
	}
	init, box, err := core.NewObfuscatedInit(int32(dc), tag, nil)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	if err := writeAll(conn, init); err != nil {
		box.Destroy()
		_ = conn.Close()
		return nil, err
	}
	return &Connection{connection: conn, transport: transport, box: box, records: false, source: newDecryptReader(conn, box, false)}, nil
}

func DialWebSocketExistingAuth(ctx context.Context, dc int, transport Transport, authKey []byte, serverSalt [8]byte, timeOffset int64) (*EncryptedSession, error) {
	if transport == PaddedIntermediate {
		return nil, ErrWSPadded
	}
	if transport != Abridged && transport != Intermediate {
		return nil, ErrWS
	}
	connection, err := DialWebSocket(ctx, dc, transport)
	if err != nil {
		return nil, err
	}
	endpoint, err := WSHandshakeEndpoint(dc)
	if err != nil {
		_ = connection.Close()
		return nil, err
	}
	return DialEncrypted(ctx, AuthResult{AuthKey: authKey, ServerSalt: serverSalt, TimeOffset: timeOffset, Endpoint: endpoint, Transport: transport, connection: connection})
}

func absDC(dc int) int {
	if dc < 0 {
		return -dc
	}
	return dc
}

func WSHandshakeEndpoint(dc int) (string, error) {
	abs := absDC(dc)
	host, ok := wsDCHosts[abs]
	if !ok {
		return "", ErrWS
	}
	return "wss://" + host + "/apiws", nil
}

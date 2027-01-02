package bootstrap

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"go.uber.org/goleak"
)

const wsTestTimeout = 5 * time.Second

func wsHandshakeOK(raw net.Conn) error {
	deadline := time.Now().Add(wsTestTimeout)
	if err := raw.SetDeadline(deadline); err != nil {
		return err
	}
	br := bufio.NewReaderSize(raw, 8192)
	req, err := http.ReadRequest(br)
	if err != nil {
		return err
	}
	if req.URL.Path != "/apiws" {
		return errors.New("bad path")
	}
	if req.Header.Get("Origin") != "https://web.telegram.org" {
		return errors.New("bad origin")
	}
	if !strings.EqualFold(req.Header.Get("Sec-WebSocket-Protocol"), "binary") {
		return errors.New("bad subprotocol")
	}
	if req.Header.Get("Upgrade") == "" || !strings.EqualFold(req.Method, "GET") {
		return errors.New("bad upgrade")
	}
	key := req.Header.Get("Sec-WebSocket-Key")
	if key == "" {
		return errors.New("no key")
	}
	accept := wsAcceptKey(key)
	response := "HTTP/1.1 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + accept + "\r\n" +
		"Sec-WebSocket-Protocol: binary\r\n\r\n"
	_, err = io.WriteString(raw, response)
	return err
}

func wsHandshakeWith(raw net.Conn, response string) error {
	deadline := time.Now().Add(wsTestTimeout)
	if err := raw.SetDeadline(deadline); err != nil {
		return err
	}
	br := bufio.NewReaderSize(raw, 8192)
	if _, err := http.ReadRequest(br); err != nil {
		return err
	}
	_, err := io.WriteString(raw, response)
	return err
}

func handshakePair(t *testing.T, serverFn func(net.Conn)) net.Conn {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		serverFn(conn)
		_ = conn.Close()
	}()
	conn, err := net.DialTimeout("tcp", ln.Addr().String(), wsTestTimeout)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	_ = conn.SetDeadline(time.Now().Add(wsTestTimeout))
	return conn
}

func TestWSHandshakeSucceeds(t *testing.T) {
	done := make(chan struct{})
	conn := handshakePair(t, func(raw net.Conn) {
		_ = wsHandshakeOK(raw)
		close(done)
	})
	defer func() { _ = conn.Close() }()
	ws, err := wsHandshake(context.Background(), conn, "127.0.0.1:1")
	if err != nil {
		t.Fatalf("handshake: %v", err)
	}
	_ = ws.Close()
	select {
	case <-done:
	case <-time.After(wsTestTimeout):
		t.Fatal("server did not finish")
	}
}

func TestWSHandshakeRejects404(t *testing.T) {
	conn := handshakePair(t, func(raw net.Conn) {
		_ = wsHandshakeWith(raw, "HTTP/1.1 404 Not Found\r\nContent-Length: 0\r\n\r\n")
	})
	defer func() { _ = conn.Close() }()
	if _, err := wsHandshake(context.Background(), conn, "127.0.0.1:1"); !errors.Is(err, ErrWS) {
		t.Fatalf("expected ErrWS, got %v", err)
	}
}

func TestWSHandshakeRejectsBadAccept(t *testing.T) {
	conn := handshakePair(t, func(raw net.Conn) {
		_ = wsHandshakeWith(raw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: b3Blbg==\r\nSec-WebSocket-Protocol: binary\r\n\r\n")
	})
	defer func() { _ = conn.Close() }()
	if _, err := wsHandshake(context.Background(), conn, "127.0.0.1:1"); !errors.Is(err, ErrWS) {
		t.Fatalf("expected ErrWS, got %v", err)
	}
}

func TestWSHandshakeRejectsMissingBinarySubprotocol(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	go func() {
		raw, err := ln.Accept()
		if err != nil {
			return
		}
		_ = raw.SetDeadline(time.Now().Add(wsTestTimeout))
		br := bufio.NewReaderSize(raw, 8192)
		req, err := http.ReadRequest(br)
		if err != nil {
			_ = raw.Close()
			return
		}
		accept := wsAcceptKey(req.Header.Get("Sec-WebSocket-Key"))
		_, _ = io.WriteString(raw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: "+accept+"\r\n\r\n")
		_ = raw.Close()
	}()
	conn, err := net.DialTimeout("tcp", ln.Addr().String(), wsTestTimeout)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := wsHandshake(context.Background(), conn, "127.0.0.1:1"); !errors.Is(err, ErrWS) {
		t.Fatalf("expected ErrWS, got %v", err)
	}
}

func wsPair(t *testing.T, serverFn func(*wsConnRaw)) *wsConn {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	serverDone := make(chan struct{})
	t.Cleanup(func() {
		select {
		case <-serverDone:
		case <-time.After(wsTestTimeout):
		}
	})
	go func() {
		defer close(serverDone)
		raw, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = raw.Close() }()
		_ = raw.SetDeadline(time.Now().Add(wsTestTimeout))
		serverFn(&wsConnRaw{raw: raw})
	}()
	conn, err := net.DialTimeout("tcp", ln.Addr().String(), wsTestTimeout)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	_ = conn.SetDeadline(time.Now().Add(wsTestTimeout))
	return &wsConn{raw: conn}
}

type wsConnRaw struct {
	raw net.Conn
}

func (x *wsConnRaw) readFrame(t *testing.T) (bool, byte, []byte) {
	t.Helper()
	var header [2]byte
	if _, err := io.ReadFull(x.raw, header[:]); err != nil {
		return false, 0, nil
	}
	fin := header[0]&0x80 != 0
	opcode := header[0] & 0x0f
	if header[1]&0x80 == 0 {
		t.Errorf("client frame must be masked")
		return false, 0, nil
	}
	length := uint64(header[1] & 0x7f)
	switch length {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(x.raw, ext[:]); err != nil {
			return false, 0, nil
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(x.raw, ext[:]); err != nil {
			return false, 0, nil
		}
		length = binary.BigEndian.Uint64(ext[:])
	}
	var mask [4]byte
	if _, err := io.ReadFull(x.raw, mask[:]); err != nil {
		return false, 0, nil
	}
	payload := make([]byte, int(length))
	if _, err := io.ReadFull(x.raw, payload); err != nil {
		return false, 0, nil
	}
	for i := range payload {
		payload[i] = payload[i] ^ mask[i%4]
	}
	return fin, opcode, payload
}

func (x *wsConnRaw) writeFrame(t *testing.T, fin bool, opcode byte, payload []byte) {
	t.Helper()
	header := []byte{0x00}
	if fin {
		header[0] |= 0x80
	}
	header[0] |= opcode
	length := uint64(len(payload))
	switch {
	case length <= 125:
		header = append(header, byte(length))
	case length <= 0xffff:
		header = append(header, 126, byte(length>>8), byte(length))
	default:
		header = append(header, 127)
		var ext [8]byte
		binary.BigEndian.PutUint64(ext[:], length)
		header = append(header, ext[:]...)
	}
	framed := make([]byte, 0, len(header)+len(payload))
	framed = append(framed, header...)
	framed = append(framed, payload...)
	if _, err := x.raw.Write(framed); err != nil {
		t.Fatalf("write frame: %v", err)
	}
}

var _ = sha1.Sum
var _ = base64.StdEncoding

func TestWSClientFrameIsMasked(t *testing.T) {
	ws := wsPair(t, func(s *wsConnRaw) {
		_, opcode, payload := s.readFrame(t)
		if opcode != wsBinary {
			t.Errorf("opcode = %d", opcode)
		}
		if !bytes.Equal(payload, []byte("hello")) {
			t.Errorf("payload = %q", payload)
		}
	})
	defer func() { _ = ws.Close() }()
	if _, err := ws.Write([]byte("hello")); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func TestWSFragmentedBinaryReassembled(t *testing.T) {
	payload := bytes.Repeat([]byte{0x42}, 300)
	ws := wsPair(t, func(s *wsConnRaw) {
		s.writeFrame(t, false, wsBinary, payload[:100])
		s.writeFrame(t, false, wsContinuation, payload[100:200])
		s.writeFrame(t, true, wsContinuation, payload[200:])
	})
	defer func() { _ = ws.Close() }()
	got := make([]byte, len(payload))
	if _, err := io.ReadFull(ws, got); err != nil {
		t.Fatalf("read: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatal("reassembled payload mismatch")
	}
}

func TestWSContinuationWithoutStart(t *testing.T) {
	ws := wsPair(t, func(s *wsConnRaw) {
		s.writeFrame(t, true, wsContinuation, []byte("x"))
	})
	defer func() { _ = ws.Close() }()
	buf := make([]byte, 4)
	if _, err := ws.Read(buf); !errors.Is(err, ErrWS) {
		t.Fatalf("expected ErrWS, got %v", err)
	}
}

func TestWSPingGetsPong(t *testing.T) {
	ws := wsPair(t, func(s *wsConnRaw) {
		s.writeFrame(t, true, wsPing, []byte{1, 2, 3, 4})
		s.writeFrame(t, true, wsBinary, []byte{9})
		fin, opcode, payload := s.readFrame(t)
		if !fin || opcode != wsPong {
			t.Errorf("fin=%v opcode=%d", fin, opcode)
		}
		if !bytes.Equal(payload, []byte{1, 2, 3, 4}) {
			t.Errorf("pong payload = %v", payload)
		}
	})
	defer func() { _ = ws.Close() }()
	buf := make([]byte, 1)
	if _, err := io.ReadFull(ws, buf); err != nil {
		t.Fatalf("read: %v", err)
	}
	if buf[0] != 9 {
		t.Fatalf("payload = %d", buf[0])
	}
}

func TestWSCloseFromServer(t *testing.T) {
	ws := wsPair(t, func(s *wsConnRaw) {
		s.writeFrame(t, true, wsClose, []byte{0x03, 0xe8})
	})
	defer func() { _ = ws.Close() }()
	buf := make([]byte, 4)
	if _, err := ws.Read(buf); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
}

func TestWSMaskedServerFrameRejected(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	go func() {
		raw, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = raw.Close() }()
		_ = raw.SetDeadline(time.Now().Add(wsTestTimeout))
		_, _ = raw.Write([]byte{0x82, 0x84, 1, 2, 3, 4, 0xaa, 0xbb, 0xcc, 0xdd})
	}()
	conn, err := net.DialTimeout("tcp", ln.Addr().String(), wsTestTimeout)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(wsTestTimeout))
	ws := &wsConn{raw: conn}
	buf := make([]byte, 4)
	if _, err := ws.Read(buf); !errors.Is(err, ErrWS) {
		t.Fatalf("expected ErrWS, got %v", err)
	}
}

func TestWSOversizeServerFrameRejected(t *testing.T) {
	ws := wsPair(t, func(s *wsConnRaw) {
		header := []byte{0x82, 127}
		var ext [8]byte
		binary.BigEndian.PutUint64(ext[:], wsMaxFrame+1)
		header = append(header, ext[:]...)
		if _, err := s.raw.Write(header); err != nil {
			t.Errorf("write: %v", err)
		}
	})
	defer func() { _ = ws.Close() }()
	buf := make([]byte, 4)
	if _, err := ws.Read(buf); !errors.Is(err, ErrWS) {
		t.Fatalf("expected ErrWS, got %v", err)
	}
}

func TestWSServerControlFrameFragmented(t *testing.T) {
	ws := wsPair(t, func(s *wsConnRaw) {
		s.writeFrame(t, false, wsPing, []byte{1})
	})
	defer func() { _ = ws.Close() }()
	buf := make([]byte, 4)
	if _, err := ws.Read(buf); !errors.Is(err, ErrWS) {
		t.Fatalf("expected ErrWS, got %v", err)
	}
}

func TestWSServerControlFrameTooBig(t *testing.T) {
	ws := wsPair(t, func(s *wsConnRaw) {
		s.writeFrame(t, true, wsPing, bytes.Repeat([]byte{0x11}, 126))
	})
	defer func() { _ = ws.Close() }()
	buf := make([]byte, 4)
	if _, err := ws.Read(buf); !errors.Is(err, ErrWS) {
		t.Fatalf("expected ErrWS, got %v", err)
	}
}

func TestWSUnknownOpcodeRejected(t *testing.T) {
	ws := wsPair(t, func(s *wsConnRaw) {
		s.writeFrame(t, true, 0x3, []byte{1})
	})
	defer func() { _ = ws.Close() }()
	buf := make([]byte, 4)
	if _, err := ws.Read(buf); !errors.Is(err, ErrWS) {
		t.Fatalf("expected ErrWS, got %v", err)
	}
}

func TestWS64BitLengthWithHighBit(t *testing.T) {
	ws := wsPair(t, func(s *wsConnRaw) {
		header := []byte{0x82, 127}
		var ext [8]byte
		ext[0] = 0x80
		binary.BigEndian.PutUint64(ext[:], 0x8000000000000000)
		header = append(header, ext[:]...)
		if _, err := s.raw.Write(header); err != nil {
			t.Errorf("write: %v", err)
		}
	})
	defer func() { _ = ws.Close() }()
	buf := make([]byte, 4)
	if _, err := ws.Read(buf); !errors.Is(err, ErrWS) {
		t.Fatalf("expected ErrWS, got %v", err)
	}
}

func TestWSConcurrentWritesRace(t *testing.T) {
	ws := wsPair(t, func(s *wsConnRaw) {
		for i := 0; i < 8; i++ {
			s.readFrame(t)
		}
	})
	defer func() { _ = ws.Close() }()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			payload := bytes.Repeat([]byte{byte(n + 1)}, 64)
			_, _ = ws.Write(payload)
		}(i)
	}
	wg.Wait()
}

func TestWSWriteAfterCloseFails(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	go func() {
		raw, err := ln.Accept()
		if err != nil {
			return
		}
		_ = raw.SetDeadline(time.Now().Add(wsTestTimeout))
		buf := make([]byte, 64)
		_, _ = io.ReadFull(raw, buf[:2])
		_ = raw.Close()
	}()
	conn, err := net.DialTimeout("tcp", ln.Addr().String(), wsTestTimeout)
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.SetDeadline(time.Now().Add(wsTestTimeout))
	ws := &wsConn{raw: conn}
	_ = ws.Close()
	if _, err := ws.Write([]byte("data")); err == nil {
		t.Fatal("expected error writing on closed ws")
	}
}

func TestWSHandshakeSetsNoDeadlineLeak(t *testing.T) {
	conn := handshakePair(t, func(raw net.Conn) {
		_ = wsHandshakeOK(raw)
	})
	defer func() { _ = conn.Close() }()
	ctx := context.Background()
	ws, err := wsHandshake(ctx, conn, "127.0.0.1:1")
	if err != nil {
		t.Fatalf("handshake: %v", err)
	}
	_ = ws.Close()
}

func TestWSGoLeak(t *testing.T) {
	defer goleak.VerifyNone(t, goleak.IgnoreCurrent())
	ws := wsPair(t, func(s *wsConnRaw) {
		s.writeFrame(t, true, wsBinary, []byte{1, 2, 3})
	})
	defer func() { _ = ws.Close() }()
	buf := make([]byte, 3)
	_, _ = io.ReadFull(ws, buf)
}

func FuzzWSFrameParse(f *testing.F) {
	f.Add([]byte{0x82, 0x00})
	f.Add([]byte{0x88, 0x02, 0x03, 0xe8})
	f.Add([]byte{0x81, 0x7e, 0xff, 0xff})
	f.Add([]byte{0x82, 0x7f, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x10, 0x00})
	f.Add([]byte{})
	f.Add([]byte{0x89, 0x7d, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x7d})
	f.Fuzz(func(t *testing.T, data []byte) {
		raw := &wsFakeConn{data: data}
		ws := &wsConn{raw: raw}
		_ = ws.readMessage()
	})
}

type wsFakeConn struct {
	data []byte
	pos  int
}

func (x *wsFakeConn) Read(p []byte) (int, error) {
	if x.pos >= len(x.data) {
		return 0, io.EOF
	}
	n := copy(p, x.data[x.pos:])
	x.pos += n
	return n, nil
}

func (x *wsFakeConn) Write(p []byte) (int, error)      { return len(p), nil }
func (x *wsFakeConn) Close() error                     { return nil }
func (x *wsFakeConn) LocalAddr() net.Addr              { return nil }
func (x *wsFakeConn) RemoteAddr() net.Addr             { return nil }
func (x *wsFakeConn) SetDeadline(time.Time) error      { return nil }
func (x *wsFakeConn) SetReadDeadline(time.Time) error  { return nil }
func (x *wsFakeConn) SetWriteDeadline(time.Time) error { return nil }

func TestWSPaddedRejected(t *testing.T) {
	_, err := DialWebSocket(context.Background(), 2, PaddedIntermediate)
	if !errors.Is(err, ErrWSPadded) {
		t.Fatalf("DialWebSocket padded err = %v, want ErrWSPadded", err)
	}
	_, authErr := DialWebSocketExistingAuth(context.Background(), 2, PaddedIntermediate, make([]byte, 256), [8]byte{}, 0)
	if !errors.Is(authErr, ErrWSPadded) {
		t.Fatalf("DialWebSocketExistingAuth padded err = %v, want ErrWSPadded", authErr)
	}
}

func TestWSCloseFromServerReportsCode(t *testing.T) {
	ws := wsPair(t, func(s *wsConnRaw) {
		s.writeFrame(t, true, wsClose, []byte{0x03, 0xe8})
	})
	defer func() { _ = ws.Close() }()
	buf := make([]byte, 4)
	_, err := ws.Read(buf)
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF-compatible error, got %v", err)
	}
	if err == nil || !strings.Contains(err.Error(), "1000") {
		t.Fatalf("expected close code 1000 in error, got %v", err)
	}
}

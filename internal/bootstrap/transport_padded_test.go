package bootstrap

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"testing"
	"time"

	"github.com/i-execute/GTG/core"
)

type scriptedFrameConn struct {
	reader *bytes.Reader
	net.Conn
}

func newScriptedFrameConn(frame []byte) net.Conn {
	return &scriptedFrameConn{reader: bytes.NewReader(frame)}
}

func (c *scriptedFrameConn) Read(p []byte) (int, error) {
	n, err := c.reader.Read(p)
	if err == io.EOF {
		return 0, io.EOF
	}
	return n, err
}

func (c *scriptedFrameConn) Write(p []byte) (int, error)      { return len(p), nil }
func (c *scriptedFrameConn) Close() error                     { return nil }
func (c *scriptedFrameConn) LocalAddr() net.Addr              { return nil }
func (c *scriptedFrameConn) RemoteAddr() net.Addr             { return nil }
func (c *scriptedFrameConn) SetDeadline(time.Time) error      { return nil }
func (c *scriptedFrameConn) SetReadDeadline(time.Time) error  { return nil }
func (c *scriptedFrameConn) SetWriteDeadline(time.Time) error { return nil }

func frameBytes(packet []byte, pad int) []byte {
	body := packet
	if pad > 0 {
		body = append(append([]byte(nil), packet...), bytes.Repeat([]byte{0xaa}, pad)...)
	}
	frame := make([]byte, 4+len(body))
	binary.LittleEndian.PutUint32(frame[:4], uint32(len(body)))
	copy(frame[4:], body)
	return frame
}

func TestPaddedWriteAllPaddingLengths(t *testing.T) {
	packet := bytes.Repeat([]byte{0x5a}, 64)
	for pad := 0; pad < 4; pad++ {
		frame := encodeIntermediateWithPad(packet, pad)
		length := binary.LittleEndian.Uint32(frame[:4])
		if int(length) != len(packet)+pad {
			t.Fatalf("pad=%d length=%d", pad, length)
		}
		if uint32(len(frame)-4) != length {
			t.Fatalf("pad=%d frame=%d length=%d", pad, len(frame), length)
		}
		if !bytes.HasPrefix(frame[4:], packet) {
			t.Fatalf("pad=%d prefix mismatch", pad)
		}
	}
}

func TestPaddedWriteBodyPaddingBound(t *testing.T) {
	packet := bytes.Repeat([]byte{0x11}, 32)
	for i := 0; i < 256; i++ {
		frame := encodeIntermediate(packet, true, time.Now())
		length := int(binary.LittleEndian.Uint32(frame[:4]))
		pad := length - len(packet)
		if pad < 0 || pad > 3 {
			t.Fatalf("pad out of bounds: %d", pad)
		}
		if int(length) != len(frame)-4 {
			t.Fatalf("length mismatch: %d vs %d", length, len(frame)-4)
		}
	}
}

func TestPaddedReadAllPaddingLengths(t *testing.T) {
	packet := bytes.Repeat([]byte{0xc3}, 128)
	for pad := 0; pad < 4; pad++ {
		conn := newScriptedFrameConn(frameBytes(packet, pad))
		connection := &Connection{connection: conn, transport: PaddedIntermediate}
		got, err := connection.readIntermediate()
		if err != nil {
			t.Fatalf("pad=%d err=%v", pad, err)
		}
		if !bytes.Equal(got, packet) {
			t.Fatalf("pad=%d packet mismatch", pad)
		}
	}
}

func TestIntermediateReadRejectsUnaligned(t *testing.T) {
	packet := bytes.Repeat([]byte{0x77}, 64)
	for pad := 1; pad < 4; pad++ {
		conn := newScriptedFrameConn(frameBytes(packet, pad))
		connection := &Connection{connection: conn, transport: Intermediate}
		if _, err := connection.readIntermediate(); err != ErrTransport {
			t.Fatalf("pad=%d expected ErrTransport, got %v", pad, err)
		}
	}
}

func TestIntermediateReadAlignedUnchanged(t *testing.T) {
	packet := bytes.Repeat([]byte{0x19}, 96)
	conn := newScriptedFrameConn(frameBytes(packet, 0))
	connection := &Connection{connection: conn, transport: Intermediate}
	got, err := connection.readIntermediate()
	if err != nil || !bytes.Equal(got, packet) {
		t.Fatalf("err=%v equal=%v", err, bytes.Equal(got, packet))
	}
}

func TestPaddedReadOversizedFrameRejected(t *testing.T) {
	header := [4]byte{}
	binary.LittleEndian.PutUint32(header[:], uint32(1)<<20+4)
	conn := newScriptedFrameConn(header[:])
	connection := &Connection{connection: conn, transport: PaddedIntermediate}
	if _, err := connection.readIntermediate(); err != ErrTransport {
		t.Fatalf("expected ErrTransport, got %v", err)
	}
}

func TestPaddedReadZeroLengthRejected(t *testing.T) {
	header := [4]byte{}
	conn := newScriptedFrameConn(header[:])
	connection := &Connection{connection: conn, transport: PaddedIntermediate}
	if _, err := connection.readIntermediate(); err != ErrTransport {
		t.Fatalf("expected ErrTransport, got %v", err)
	}
}

func TestPaddedReadMaxLength(t *testing.T) {
	const max = 1 << 20
	packet := bytes.Repeat([]byte{0x2b}, max)
	conn := newScriptedFrameConn(frameBytes(packet, 0))
	connection := &Connection{connection: conn, transport: PaddedIntermediate}
	got, err := connection.readIntermediate()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != max {
		t.Fatalf("len=%d", len(got))
	}
}

func TestQuickAckPassthrough(t *testing.T) {
	header := [4]byte{}
	binary.LittleEndian.PutUint32(header[:], 0x80000001)
	conn := newScriptedFrameConn(header[:])
	connection := &Connection{connection: conn, transport: Intermediate}
	got, err := connection.readIntermediate()
	if err != nil || len(got) != 4 || binary.LittleEndian.Uint32(got) != 0x80000001 {
		t.Fatalf("err=%v got=%x", err, got)
	}
}

func TestPaddedTransportEndToEndObfuscation(t *testing.T) {
	secret := append([]byte{0xdd}, bytes.Repeat([]byte{0x42}, 16)...)
	for iteration := 0; iteration < 128; iteration++ {
		init, clientBox, err := core.NewObfuscatedInit(2, [4]byte{0xdd, 0xdd, 0xdd, 0xdd}, secret)
		if err != nil {
			t.Fatal(err)
		}
		serverBox, err := core.NewObfuscationFromInit(init, secret)
		if err != nil {
			clientBox.Destroy()
			t.Fatal(err)
		}
		var wire bytes.Buffer
		capture := &captureConn{w: &wire}
		client := &Connection{connection: capture, transport: PaddedIntermediate, box: clientBox}
		packet := bytes.Repeat([]byte{0x99}, 64)
		if err := client.WritePacket(packet); err != nil {
			clientBox.Destroy()
			serverBox.Destroy()
			t.Fatal(err)
		}
		serverConn := newScriptedFrameConn(wire.Bytes())
		server := &Connection{connection: serverConn, transport: PaddedIntermediate, source: newDecryptReader(serverConn, serverBox, false)}
		got, err := server.ReadPacket()
		if err != nil {
			clientBox.Destroy()
			serverBox.Destroy()
			t.Fatalf("iteration=%d err=%v", iteration, err)
		}
		if !bytes.Equal(got, packet) {
			clientBox.Destroy()
			serverBox.Destroy()
			t.Fatalf("iteration=%d packet mismatch", iteration)
		}
		clientBox.Destroy()
		serverBox.Destroy()
	}
}

func TestPaddedTransportEndToEndNoObfuscation(t *testing.T) {
	for pad := 0; pad < 4; pad++ {
		packet := bytes.Repeat([]byte{0x64}, 32)
		frame := frameBytes(packet, pad)
		serverConn := newScriptedFrameConn(frame)
		server := &Connection{connection: serverConn, transport: PaddedIntermediate}
		got, err := server.ReadPacket()
		if err != nil {
			t.Fatalf("pad=%d err=%v", pad, err)
		}
		if !bytes.Equal(got, packet) {
			t.Fatalf("pad=%d mismatch", pad)
		}
	}
}

func FuzzPaddedIntermediateRead(f *testing.F) {
	seedPacket := bytes.Repeat([]byte{0x01}, 32)
	f.Add(frameBytes(seedPacket, 0))
	f.Add(frameBytes(seedPacket, 1))
	f.Add(frameBytes(seedPacket, 2))
	f.Add(frameBytes(seedPacket, 3))
	f.Add([]byte{0xff, 0xff, 0xff, 0x7f})
	f.Add([]byte{0x00, 0x00, 0x00, 0x00})
	f.Fuzz(func(t *testing.T, data []byte) {
		conn := newScriptedFrameConn(data)
		connection := &Connection{connection: conn, transport: PaddedIntermediate}
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("panic on input: %v", r)
				}
			}()
			_, _ = connection.readIntermediate()
		}()
	})
}

type captureConn struct {
	net.Conn
	w *bytes.Buffer
}

func (c *captureConn) Read(p []byte) (int, error)       { return 0, io.EOF }
func (c *captureConn) Write(p []byte) (int, error)      { return c.w.Write(p) }
func (c *captureConn) Close() error                     { return nil }
func (c *captureConn) LocalAddr() net.Addr              { return nil }
func (c *captureConn) RemoteAddr() net.Addr             { return nil }
func (c *captureConn) SetDeadline(time.Time) error      { return nil }
func (c *captureConn) SetReadDeadline(time.Time) error  { return nil }
func (c *captureConn) SetWriteDeadline(time.Time) error { return nil }

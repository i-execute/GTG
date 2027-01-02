package bootstrap

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"testing"
)

type capturedWSWrite struct {
	wsFakeConn
	wire bytes.Buffer
	step int
}

func (c *capturedWSWrite) Write(p []byte) (int, error) {
	n := min(len(p), c.step)
	return c.wire.Write(p[:n])
}
func TestWSWriteAccountsForEntireFrame(t *testing.T) {
	for _, n := range []int{0, 7, 125, 126, 65535, 65536} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			c := &capturedWSWrite{step: 13}
			ws := &wsConn{raw: c}
			input := bytes.Repeat([]byte{0x61}, n)
			got, err := ws.Write(input)
			if err != nil || got != len(input) {
				t.Fatal(got, err)
			}
			wire := c.wire.Bytes()
			off := 2
			if n >= 126 {
				off = 4
			}
			if n >= 65536 {
				off = 10
			}
			if len(wire) != off+4+n {
				t.Fatalf("reported %d bytes but wire captured %d, expected %d", got, len(wire), off+4+n)
			}
			if wire[0] != 0x82 || wire[1]&0x80 == 0 {
				t.Fatal("header")
			}
			var declared uint64
			switch off {
			case 2:
				declared = uint64(wire[1] & 0x7f)
			case 4:
				declared = uint64(binary.BigEndian.Uint16(wire[2:4]))
			case 10:
				declared = binary.BigEndian.Uint64(wire[2:10])
			}
			if declared != uint64(n) {
				t.Fatalf("declared %d", declared)
			}
			for i, b := range wire[off+4:] {
				if b^wire[off+i%4] != 0x61 || input[i] != 0x61 {
					t.Fatalf("byte %d", i)
				}
			}
		})
	}
	c := &capturedWSWrite{step: 0}
	if n, e := (&wsConn{raw: c}).Write([]byte("X")); e == nil || n != 0 {
		t.Fatalf("no progress: %d,%v", n, e)
	}
}
func BenchmarkWSBinaryFrameWrite(b *testing.B) {
	for _, n := range []int{1024, 64 << 10, 512 << 10} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			ws := &wsConn{raw: new(wsFakeConn)}
			p := bytes.Repeat([]byte{0xb3}, n)
			b.ReportAllocs()
			b.SetBytes(int64(n))
			b.ResetTimer()
			for range b.N {
				if _, e := ws.Write(p); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}

type wsErroredWrite struct {
	wsFakeConn
	full    bool
	stopped bool
}

func (c *wsErroredWrite) Write(p []byte) (int, error) {
	if c.full {
		return len(p), io.ErrClosedPipe
	}
	return 1, io.ErrClosedPipe
}
func (c *wsErroredWrite) Close() error { c.stopped = true; return nil }
func TestWSWriteDistinguishesPartialAndCompleteFramesOnError(t *testing.T) {
	for _, full := range []bool{false, true} {
		c := &wsErroredWrite{full: full}
		ws := &wsConn{raw: c}
		n, e := ws.Write([]byte("abcd"))
		if !errors.Is(e, io.ErrClosedPipe) {
			t.Fatal(e)
		}
		if full && n != 4 || !full && (n != 0 || !c.stopped) {
			t.Fatalf("full=%t n=%d closed=%t", full, n, c.stopped)
		}
	}
}

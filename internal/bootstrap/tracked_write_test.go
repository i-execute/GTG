package bootstrap

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"os"
	"testing"
	"time"
)

type limitedFrameConn struct {
	net.Conn
	written   bytes.Buffer
	remaining int
}

func (c *limitedFrameConn) Write(data []byte) (int, error) {
	n := min(len(data), c.remaining, 3)
	c.written.Write(data[:n])
	c.remaining -= n
	if c.remaining == 0 {
		return n, io.ErrClosedPipe
	}
	return n, nil
}

func TestTrackedFramePartialWrites(t *testing.T) {
	for _, transport := range []Transport{Intermediate, Abridged, PaddedIntermediate} {
		for _, limit := range []int{0, 1, 4, 9, 37} {
			conn := &limitedFrameConn{remaining: limit}
			x := Connection{connection: conn, transport: transport}
			n, err := x.WritePacketTracked(make([]byte, 64))
			if err != io.ErrClosedPipe || n != limit || conn.written.Len() != limit {
				t.Fatalf("transport=%v limit=%d: count=%d buffered=%d error=%v", transport, limit, n, conn.written.Len(), err)
			}
		}
	}
}

func TestReadPacketHonorsExpiredDeadlineBetweenFrames(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	done := make(chan struct{})
	defer close(done)
	go func() {
		peer, err := ln.Accept()
		if err != nil {
			return
		}
		defer peer.Close()
		var opening [4]byte
		if _, err = io.ReadFull(peer, opening[:]); err != nil {
			return
		}
		var frames [24]byte
		binary.LittleEndian.PutUint32(frames[:], 8)
		binary.LittleEndian.PutUint32(frames[12:], 8)
		if err := writeAll(peer, frames[:]); err != nil {
			return
		}
		<-done
	}()
	c, err := Dial(context.Background(), ln.Addr().String(), Intermediate)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ReadPacket(); err != nil {
		t.Fatal(err)
	}
	if err := c.SetDeadline(time.Now().Add(-time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ReadPacket(); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("expected deadline error, got %v", err)
	}
}

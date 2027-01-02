package bootstrap

import (
	"context"
	"errors"
	"io"
	"net"
	"sync"
	"testing"
	"time"
)

type noticedWSWrite struct {
	net.Conn
	once    sync.Once
	writing chan struct{}
}

func (c *noticedWSWrite) Write(p []byte) (int, error) {
	c.once.Do(func() { close(c.writing) })
	return c.Conn.Write(p)
}
func TestWSCloseUnblocksBlockedWriter(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	conn := &noticedWSWrite{Conn: a, writing: make(chan struct{})}
	ws := &wsConn{raw: conn}
	written := make(chan error, 1)
	go func() { _, e := ws.Write([]byte("binary message")); written <- e }()
	<-conn.writing
	closed := make(chan error, 1)
	go func() { closed <- ws.Close() }()
	select {
	case <-closed:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("Close stuck behind blocked peer")
	}
	select {
	case e := <-written:
		if e == nil {
			t.Fatal("blocked write reported success")
		}
	case <-time.After(time.Second):
		t.Fatal("writer still blocked")
	}
}
func TestWSRemoteCloseDoesNotWaitForPeerRead(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	go func() { _, _ = b.Write([]byte{0x88, 2, 3, 232}) }()
	ws := &wsConn{raw: a}
	done := make(chan error, 1)
	go func() { _, e := ws.Read(make([]byte, 1)); done <- e }()
	select {
	case e := <-done:
		if !errors.Is(e, io.EOF) {
			t.Fatal(e)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("waiting for remote close acknowledgement blocked Read")
	}
}
func TestWSReadZeroNeverWaitsForNetwork(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	ws := &wsConn{raw: a}
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() { _, e := ws.Read(nil); done <- e }()
	select {
	case e := <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-ctx.Done():
		t.Fatal("empty read blocked")
	}
}
func TestWSConcurrentReadsPreserveStream(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	ws := &wsConn{raw: a}
	go func() { _, _ = b.Write([]byte{0x82, 2, 'A', 'B'}) }()
	recv := make(chan byte, 2)
	for range 2 {
		go func() { buf := []byte{0}; _, _ = io.ReadFull(ws, buf); recv <- buf[0] }()
	}
	var got []byte
	for range 2 {
		select {
		case v := <-recv:
			got = append(got, v)
		case <-time.After(500 * time.Millisecond):
			t.Fatal("concurrent read lost payload")
		}
	}
	if string(got) != "AB" && string(got) != "BA" {
		t.Fatalf("payload %q", got)
	}
}

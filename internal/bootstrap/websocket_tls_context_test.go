package bootstrap

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

func TestWSTLSContextDuringHandshake(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		c, e := dialWSTLS(ctx, "localhost", l.Addr().String())
		if e == nil {
			c.Close()
		}
		result <- e
	}()
	peer, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	if err := peer.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	var header [5]byte
	if _, err := io.ReadFull(peer, header[:]); err != nil {
		t.Fatalf("no client handshake: %v", err)
	}
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v, want context.Canceled", err)
		}
	case <-time.After(750 * time.Millisecond):
		t.Fatal("TLS dial outlived caller cancellation")
	}
}

func TestWSTLSExpiredDeadline(t *testing.T) {
	ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancel()
	c, err := dialWSTLS(ctx, "localhost", "127.0.0.1:0")
	if c != nil {
		c.Close()
		t.Fatal("connected after deadline")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want context.DeadlineExceeded", err)
	}
}

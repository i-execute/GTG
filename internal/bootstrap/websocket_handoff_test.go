package bootstrap

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestWSUpgradeAndFirstFrameMayShareARead(t *testing.T) {
	raw, server := net.Pipe()
	defer raw.Close()
	defer server.Close()
	done := make(chan error, 1)
	go func() {
		req, e := http.ReadRequest(bufio.NewReader(server))
		if e != nil {
			done <- e
			return
		}
		response := fmt.Sprintf("HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Accept: %s\r\nSec-WebSocket-Protocol: binary\r\n\r\n", wsAcceptKey(req.Header.Get("Sec-WebSocket-Key")))
		_, e = server.Write(append([]byte(response), 0x82, 3, 'G', 'T', 'G'))
		done <- e
	}()
	ws, e := wsHandshake(t.Context(), raw, "localhost")
	if e != nil {
		t.Fatal(e)
	}
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	_ = ws.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	b := make([]byte, 3)
	if _, e = io.ReadFull(ws, b); e != nil || string(b) != "GTG" {
		t.Fatalf("first frame %q %v", b, e)
	}
}
func TestWSUpgradeFollowsCancellationWithoutDeadline(t *testing.T) {
	raw, server := net.Pipe()
	defer raw.Close()
	defer server.Close()
	entered := make(chan struct{})
	go func() { _, _ = http.ReadRequest(bufio.NewReader(server)); close(entered) }()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := wsHandshake(ctx, raw, "localhost"); done <- err }()
	<-entered
	cancel()
	select {
	case e := <-done:
		if !errors.Is(e, context.Canceled) {
			t.Fatalf("cause=%v", e)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("HTTP upgrade ignored cancellation")
	}
}

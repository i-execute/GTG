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

type limitedWSWrite struct {
	net.Conn
	max int
}

func (c *limitedWSWrite) Write(p []byte) (int, error) { return c.Conn.Write(p[:min(len(p), c.max)]) }
func TestWSUpgradeRequiresNegotiatedTokens(t *testing.T) {
	for _, tc := range []struct {
		name, connection, protocol string
		ok                         bool
	}{{"case_and_list", "Connection: keep-alive, uPgRaDe\r\n", "binary", true}, {"multiple_headers", "Connection: keep-alive\r\nConnection: Upgrade\r\n", "binary", true}, {"missing", "", "binary", false}, {"different", "Connection: keep-alive\r\n", "binary", false}, {"similar", "Connection: Upgraded\r\n", "binary", false}, {"subprotocol_case", "Connection: Upgrade\r\n", "Binary", false}} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := net.Pipe()
			defer a.Close()
			defer b.Close()
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			go func() {
				req, e := http.ReadRequest(bufio.NewReader(b))
				if e != nil {
					return
				}
				_, _ = fmt.Fprintf(b, "HTTP/1.1 101 Switching Protocols\r\n%sUpgrade: WebSocket\r\nSec-WebSocket-Accept: %s\r\nSec-WebSocket-Protocol: %s\r\n\r\n", tc.connection, wsAcceptKey(req.Header.Get("Sec-WebSocket-Key")), tc.protocol)
			}()
			var raw net.Conn = a
			if tc.name == "multiple_headers" {
				raw = &limitedWSWrite{a, 9}
			}
			c, e := wsHandshake(ctx, raw, "localhost")
			if tc.ok {
				if c == nil || e != nil {
					t.Fatal(e)
				}
			} else if c != nil || !errors.Is(e, ErrWS) {
				t.Fatal(c, e)
			}
		})
	}
}
func TestWSRejectedUpgradeDoesNotWaitForHTTPBody(t *testing.T) {
	raw, server := net.Pipe()
	defer raw.Close()
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	written := make(chan struct{})
	go func() {
		_, _ = http.ReadRequest(bufio.NewReader(server))
		_, _ = io.WriteString(server, "HTTP/1.1 503 Service Unavailable\r\nContent-Length: 30\r\n\r\n")
		close(written)
	}()
	done := make(chan error, 1)
	go func() { _, e := wsHandshake(ctx, raw, "localhost"); done <- e }()
	<-written
	select {
	case e := <-done:
		if !errors.Is(e, ErrWS) {
			t.Fatal(e)
		}
	case <-time.After(300 * time.Millisecond):
		t.Fatal("already-rejected upgrade waited for response-body delivery")
	}
}

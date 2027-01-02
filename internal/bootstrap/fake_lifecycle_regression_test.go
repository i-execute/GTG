package bootstrap

import (
	"net"
	"testing"
	"testing/synctest"
)

func TestFakeRejectsAcceptedSocketAfterShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		server := &FakeServer{conns: make(map[*Connection]struct{})}
		server.closed.Store(true)
		conn, peer := net.Pipe()
		defer peer.Close()
		done := make(chan struct{})
		go func() { server.serve(conn); close(done) }()
		synctest.Wait()
		select {
		case <-done:
		default:
			_ = peer.Close()
			<-done
			t.Fatal("socket accepted during shutdown kept a new reader blocked")
		}
	})
}

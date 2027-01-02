package bootstrap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

func TestExchangeCancellationInterruptsBlockedRead(t *testing.T) {
	testSessionCancellation(t, func(x *EncryptedSession, ctx context.Context) error {
		_, _, err := x.Exchange(ctx, []byte{1, 2, 3, 4})
		return err
	})
}

func TestPingCancellationInterruptsBlockedRead(t *testing.T) {
	testSessionCancellation(t, func(x *EncryptedSession, ctx context.Context) error { return x.PingContext(ctx, 7) })
}

func testSessionCancellation(t *testing.T, invoke func(*EncryptedSession, context.Context) error) {
	t.Helper()
	local, remote := net.Pipe()
	defer remote.Close()
	defer local.Close()
	box, err := newPacketBox(bytes.Repeat([]byte{7}, 256))
	if err != nil {
		t.Fatal(err)
	}
	x := &EncryptedSession{connection: &Connection{connection: local, transport: Intermediate}, box: box}
	defer x.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	read := make(chan struct{})
	go func() {
		var first [1]byte
		_, _ = remote.Read(first[:])
		close(read)
		_, _ = io.Copy(io.Discard, remote)
	}()
	done := make(chan error, 1)
	go func() { done <- invoke(x, ctx) }()
	select {
	case <-read:
	case <-time.After(time.Second):
		t.Fatal("exchange did not write")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancel error: %v", err)
		}
	case <-time.After(300 * time.Millisecond):
		_ = remote.Close()
		<-done
		t.Fatal("cancelled exchange stayed blocked without a deadline")
	}
}

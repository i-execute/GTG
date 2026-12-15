package bootstrap

import (
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/core"
)

type countingConn struct {
	net.Conn
	writes atomic.Int64
}

func (x *countingConn) Write(packet []byte) (int, error) {
	x.writes.Add(1)
	return x.Conn.Write(packet)
}

func TestStreamWriterCoalescesQueuedRPCs(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	go func() {
		drain := make([]byte, 1<<16)
		for {
			if _, err := server.Read(drain); err != nil {
				return
			}
		}
	}()
	secret := []byte("0123456789abcdef")
	_, box, err := core.NewObfuscatedInit(2, [4]byte{0xee, 0xee, 0xee, 0xee}, secret)
	if err != nil {
		t.Fatal(err)
	}
	defer box.Destroy()
	counting := &countingConn{Conn: client}
	connection := &Connection{connection: counting, transport: Intermediate, box: box}
	key := make([]byte, 256)
	for index := range key {
		key[index] = byte(index*7 + 1)
	}
	packets, err := newPacketBox(key)
	if err != nil {
		t.Fatal(err)
	}
	var salt [8]byte
	salt[3] = 9
	var sessionID [8]byte
	sessionID[0] = 1
	session := &EncryptedSession{connection: connection, box: packets, salt: salt, sessionID: sessionID}
	stream := &Stream{
		session:    session,
		connection: connection,
		done:       make(chan struct{}),
		writes:     make(chan *streamWrite, maxPendingRPCs),
		pending:    make(map[uint64]chan streamReply),
		ackNotify:  make(chan struct{}, 1),
	}
	defer func() {
		stream.fail(ErrStreamClosed)
		stream.wg.Wait()
	}()
	const queued = 8
	for index := 0; index < queued; index++ {
		body := make([]byte, 8)
		body[0] = 1
		stream.writes <- &streamWrite{body: body, content: true}
	}
	stream.wg.Add(1)
	go stream.writer()
	deadline := time.Now().Add(5 * time.Second)
	for counting.writes.Load() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("writer never reached the socket")
		}
		time.Sleep(time.Millisecond)
	}
	time.Sleep(50 * time.Millisecond)
	if got := counting.writes.Load(); got != 1 {
		t.Fatalf("socket writes = %d, want a single coalesced write for %d queued RPCs", got, queued)
	}
}

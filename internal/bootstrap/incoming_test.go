package bootstrap

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"testing"
	"time"

	tlschema "github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func TestReceivedWindowRetainsLargestIdentifiers(t *testing.T) {
	var window receivedIDs
	for i := 0; i < receivedIDLimit*4; i++ {
		// A permutation, rather than monotonically increasing arrival order.
		id := uint64((i*73)%(receivedIDLimit*4) + 1)
		window.remember(id)
		if len(window.ids) > receivedIDLimit || len(window.ids) != len(window.heap) {
			t.Fatal("unbounded/inconsistent replay window")
		}
	}
	if len(window.heap) != receivedIDLimit || window.heap[0] != 3*receivedIDLimit+1 {
		t.Fatal("window forgot arrival order instead of the lowest identifiers")
	}
	for id := uint64(1); id <= receivedIDLimit*4; id++ {
		if window.remember(id) {
			t.Fatalf("evicted/retained identifier %d was replayed", id)
		}
	}
	var cold receivedIDs
	if !cold.remember(9) || cold.remember(5) || cold.remember(9) || !cold.remember(13) {
		t.Fatal("cold window did not reject lower/duplicate identifiers")
	}
}

func serverIDAt(now time.Time) uint64 {
	var ids messageIDs
	return ids.next(now) | 1
}

func TestServerIdentifierTimeBounds(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	for _, offset := range []time.Duration{-300 * time.Second, -time.Second, 0, 30 * time.Second} {
		if !validServerID(serverIDAt(now.Add(offset)), now) {
			t.Fatalf("valid timestamp rejected: %s", offset)
		}
	}
	for _, id := range []uint64{0, serverIDAt(now) &^ 1, serverIDAt(now.Add(-300*time.Second - time.Millisecond)), serverIDAt(now.Add(30*time.Second + time.Millisecond))} {
		if validServerID(id, now) {
			t.Fatal("invalid parity/time accepted")
		}
	}
}

func TestAcknowledgementMatchesSchemaEncoding(t *testing.T) {
	ids := []uint64{9007199254740993, ^uint64(0)}
	wire, err := tlschema.Builtin().Encode(tl.Dynamic{Name: "msgs_ack", Fields: map[string]any{"msg_ids": []any{int64(ids[0]), int64(ids[1])}}})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(acknowledgement(ids), wire) || acknowledgement(nil) != nil {
		t.Fatal("ack batch lost a 64-bit identifier or sent an empty frame")
	}
}

func TestCompressedContainerHasAggregateDecodeBudget(t *testing.T) {
	// Each child respects the individual 1 MiB limit, while their aggregate
	// would exceed the per-frame budget without the shared recursive counter.
	plain := make([]byte, 1<<20)
	copy(plain, []byte{1, 2, 3, 4})
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write(plain); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	packed := encoder{}
	packed.u32(constructorGzipPacked)
	packed.bytes(compressed.Bytes())
	children := make([][]byte, 64)
	for i := range children {
		children[i] = packed.data
	}
	container := serviceContainer(children...)
	messages, err := splitStreamMessages(container, ^uint64(0), 0, 0)
	if !errors.Is(err, ErrReceiveLimit) || len(messages) != 0 {
		clearIncoming(messages)
		t.Fatal("compressed children exceeded the aggregate budget", err)
	}
}

func incomingSession(t *testing.T) *EncryptedSession {
	t.Helper()
	box, err := newPacketBox(bytes.Repeat([]byte{9}, 256))
	if err != nil {
		t.Fatal(err)
	}
	x := &EncryptedSession{box: box, sessionID: [8]byte{1, 2, 3}}
	t.Cleanup(func() { _ = x.Close() })
	return x
}

func incomingPacket(t *testing.T, x *EncryptedSession, id uint64, seq uint32, body []byte) []byte {
	t.Helper()
	plain := make([]byte, 32+len(body))
	copy(plain[:8], x.salt[:])
	copy(plain[8:16], x.sessionID[:])
	binary.LittleEndian.PutUint64(plain[16:24], id)
	binary.LittleEndian.PutUint32(plain[24:28], seq)
	binary.LittleEndian.PutUint32(plain[28:32], uint32(len(body)))
	copy(plain[32:], body)
	packet, err := x.box.seal(plain, false)
	clear(plain)
	if err != nil {
		t.Fatal(err)
	}
	return packet
}

func TestIncomingContainerPreservesOrderAndRejectsDuplicateChildren(t *testing.T) {
	x := incomingSession(t)
	first, second := []byte{1, 2, 3, 4}, []byte{5, 6, 7, 8}
	body := serviceContainer(first, second)
	// Older child arrives later in the same container. ID checks must not
	// reorder application callbacks or reject the lower child in a cold window.
	a, b := binary.LittleEndian.Uint64(body[8:16]), binary.LittleEndian.Uint64(body[28:36])
	binary.LittleEndian.PutUint64(body[8:16], b)
	binary.LittleEndian.PutUint64(body[28:36], a)
	id := serviceResponseID()
	packet := incomingPacket(t, x, id, 0, body)
	frame, err := x.decodeIncoming(packet)
	if err != nil || len(frame.messages) != 2 || !bytes.Equal(frame.messages[0].body, first) || !bytes.Equal(frame.messages[1].body, second) {
		t.Fatal("container order or cold replay validation failed", err)
	}
	clearIncoming(frame.messages)
	// A new envelope carrying already-seen children does not redeliver them.
	packet = incomingPacket(t, x, serviceResponseID(), 0, body)
	frame, err = x.decodeIncoming(packet)
	if err != nil || len(frame.messages) != 0 {
		t.Fatal("contained replay was delivered", err)
	}
}

func TestIncomingRejectsInvalidParityTimeAndContainerOrdering(t *testing.T) {
	x := incomingSession(t)
	body := []byte{1, 2, 3, 4}
	for _, id := range []uint64{serverIDAt(time.Now()) &^ 1, serverIDAt(time.Now().Add(-time.Hour)), serverIDAt(time.Now().Add(time.Hour))} {
		frame, err := x.decodeIncoming(incomingPacket(t, x, id, 1, body))
		if err != nil || frame != nil {
			t.Fatal("invalid identifier was delivered", err)
		}
	}
	container := serviceContainer(body)
	id := serviceResponseID()
	binary.LittleEndian.PutUint64(container[8:16], id+4)
	if _, err := x.decodeIncoming(incomingPacket(t, x, id, 0, container)); err == nil {
		t.Fatal("container accepted a newer child identifier")
	}
}

func TestAuthenticatedClockCorrectionAndReplay(t *testing.T) {
	for _, offset := range []int64{-3600, 3600} {
		x := incomingSession(t)
		x.offset = offset
		sentID := x.messages.next(time.Now().Add(time.Duration(offset) * time.Second))
		x.sent.record(sentID)
		body := make([]byte, 20)
		binary.LittleEndian.PutUint32(body, 0xa7eff811)
		binary.LittleEndian.PutUint64(body[4:], sentID)
		binary.LittleEndian.PutUint32(body[16:], 16)
		packet := incomingPacket(t, x, serviceResponseID(), 0, body)
		frame, err := x.decodeIncoming(packet)
		if err != nil || frame == nil || len(frame.messages) != 1 || x.offset < -1 || x.offset > 1 || x.messages.last != 0 {
			t.Fatal("authenticated clock correction failed", err)
		}
		clearIncoming(frame.messages)
		x.offset = 3600
		frame, err = x.decodeIncoming(packet)
		if err != nil || frame != nil || x.offset != 3600 {
			t.Fatal("replay reset the clock", err)
		}
	}
	x := incomingSession(t)
	x.offset = 3600
	sentID := x.messages.next(time.Now().Add(time.Hour))
	x.sent.record(sentID)
	body := make([]byte, 20)
	binary.LittleEndian.PutUint32(body, 0xa7eff811)
	binary.LittleEndian.PutUint64(body[4:], sentID+4) // never sent
	binary.LittleEndian.PutUint32(body[16:], 17)
	frame, err := x.decodeIncoming(incomingPacket(t, x, serviceResponseID(), 0, body))
	if err != nil || frame != nil || x.offset != 3600 {
		t.Fatal("unrelated notification changed the clock", err)
	}
}

func TestSynchronousAndContinuousReceiveShareReplayChecks(t *testing.T) {
	for _, streaming := range []bool{false, true} {
		x := incomingSession(t)
		var wire []byte
		base := serverIDAt(time.Now())
		for i, delta := range []uint64{0, 8, 4, 8, 0} {
			body := []byte{byte(i + 1), 2, 3, 4}
			packet := incomingPacket(t, x, base+delta, 0, body)
			wire = append(wire, frameBytes(packet, 0)...)
		}
		x.connection = &Connection{connection: newScriptedFrameConn(wire), transport: Intermediate}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		var got []byte
		if streaming {
			stream, err := x.StartStream(8)
			if err != nil {
				t.Fatal(err)
			}
			for {
				body, err := stream.Next(ctx)
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				got = append(got, body[0])
				clear(body)
			}
		} else {
			for {
				frame, err := x.readFrame()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				for _, message := range frame.messages {
					got = append(got, message.body[0])
				}
				clearIncoming(frame.messages)
			}
		}
		cancel()
		if !bytes.Equal(got, []byte{1, 2, 3}) {
			t.Fatalf("streaming=%v: duplicates/order changed: %v", streaming, got)
		}
	}
}

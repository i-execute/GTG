package bootstrap

import (
	"encoding/binary"
	"slices"
	"time"
)

const receivedIDLimit = 4096
const sentIDLimit = 256

// receivedIDs retains the largest N received identifiers, not the last N
// arrivals. Identifiers below its minimum cannot become new again.
// The min-heap avoids a linear scan/shift on every received message.
type receivedIDs struct {
	ids  map[uint64]struct{}
	heap []uint64
}

func (w *receivedIDs) rejects(id uint64) bool {
	_, exists := w.ids[id]
	return id == 0 || exists || (len(w.heap) > 0 && id < w.heap[0])
}

func (w *receivedIDs) remember(id uint64) bool {
	if w.rejects(id) {
		return false
	}
	if w.ids == nil {
		w.ids = make(map[uint64]struct{})
		w.heap = make([]uint64, 0, receivedIDLimit)
	}
	if len(w.heap) == receivedIDLimit {
		delete(w.ids, w.heap[0])
		w.heap[0] = id
		for i := 0; ; {
			child := i*2 + 1
			if child >= len(w.heap) {
				break
			}
			if right := child + 1; right < len(w.heap) && w.heap[right] < w.heap[child] {
				child = right
			}
			if w.heap[i] <= w.heap[child] {
				break
			}
			w.heap[i], w.heap[child] = w.heap[child], w.heap[i]
			i = child
		}
	} else {
		w.heap = append(w.heap, id)
		for i := len(w.heap) - 1; i > 0; {
			parent := (i - 1) / 2
			if w.heap[parent] <= w.heap[i] {
				break
			}
			w.heap[parent], w.heap[i] = w.heap[i], w.heap[parent]
			i = parent
		}
	}
	w.ids[id] = struct{}{}
	return true
}

// sentIDRing tracks the most recent outgoing client message IDs so
// bad_msg_notification(16/17) clock corrections bind to an exact recorded
// message sent by this session rather than a broad numeric range.
type sentIDRing struct {
	ids  map[uint64]struct{}
	ring [sentIDLimit]uint64
	head int
}

func (r *sentIDRing) record(id uint64) {
	if id == 0 {
		return
	}
	if r.ids == nil {
		r.ids = make(map[uint64]struct{}, sentIDLimit)
	}
	if old := r.ring[r.head]; old != 0 {
		delete(r.ids, old)
	}
	r.ring[r.head] = id
	r.head = (r.head + 1) % sentIDLimit
	r.ids[id] = struct{}{}
}

func (r *sentIDRing) contains(id uint64) bool {
	if id == 0 || r.ids == nil {
		return false
	}
	_, ok := r.ids[id]
	return ok
}

func (r *sentIDRing) clear() {
	clear(r.ring[:])
	r.ids = nil
	r.head = 0
}

func validServerID(id uint64, now time.Time) bool {
	if id&1 == 0 {
		return false
	}
	stamp := serverMessageTime(id)
	return !stamp.Before(now.Add(-300*time.Second)) && !stamp.After(now.Add(30*time.Second))
}

func serverMessageTime(id uint64) time.Time {
	ns := int64(uint64(uint32(id)) * 1_000_000_000 >> 32)
	return time.Unix(int64(id>>32), ns)
}

type incomingFrame struct {
	id       uint64
	seq      uint32
	messages []streamMessage
	acks     []uint64
}

// Called with the session state mutex held, never while performing socket I/O.
func (x *EncryptedSession) decodeIncoming(packet []byte) (*incomingFrame, error) {
	plain, err := x.box.open(packet, true)
	if err != nil || len(plain) < 36 {
		releaseBytes(plain)
		return nil, ErrEncrypted
	}
	defer releaseBytes(plain)
	length := int(binary.LittleEndian.Uint32(plain[28:32]))
	if string(plain[8:16]) != string(x.sessionID[:]) || length < 4 || length&3 != 0 || length > len(plain)-32 {
		return nil, ErrEncrypted
	}
	id := binary.LittleEndian.Uint64(plain[16:24])
	seq := binary.LittleEndian.Uint32(plain[24:28])
	if id&1 == 0 {
		return nil, nil
	}
	messages, err := splitStreamMessages(plain[32:32+length], id, seq, 0)
	if err != nil {
		return nil, err
	}
	if x.diag != nil {
		var outerCtor uint32
		if length >= 4 {
			outerCtor = binary.LittleEndian.Uint32(plain[32:36])
		}
		x.diag.record(FrameDiag{
			Direction:   "in",
			Constructor: outerCtor,
			SeqNo:       seq,
			BodyLen:     length,
			PlainLen:    len(plain),
			CipherLen:   len(packet),
			SaltGen:     x.saltGen,
		}, id)
	}
	now := time.Now()
	serverNow := now.Add(time.Duration(x.offset) * time.Second)
	duplicate := x.received.rejects(id)
	if !duplicate {
		// Only an authenticated notification referring to an exact message ID
		// sent by this session can correct an initially wrong client clock. A
		// captured duplicate never changes time or resets the replay window.
		correct := false
		for _, message := range messages {
			if validServerID(message.id, serverMessageTime(id)) && x.clockCorrection(message.body) {
				correct = true
				break
			}
		}
		if correct {
			x.offset = int64(id>>32) - now.Unix()
			x.messages.last = 0
			x.sent.clear()
			x.saltGen++
			serverNow = now.Add(time.Duration(x.offset) * time.Second)
		}
	}
	if !validServerID(id, serverNow) {
		clearIncoming(messages)
		return nil, nil
	}
	frame := &incomingFrame{id: id, seq: seq}
	if seq&1 != 0 {
		frame.acks = append(frame.acks, id)
	}
	for _, message := range messages {
		if !validServerID(message.id, serverNow) {
			continue
		}
		if message.content && message.id != id {
			frame.acks = append(frame.acks, message.id)
		}
	}
	if duplicate {
		clearIncoming(messages)
		return frame, nil
	}
	kept := messages[:0]
	if len(messages) == 1 {
		message := messages[0]
		if validServerID(message.id, serverNow) && x.received.remember(message.id) {
			kept = append(kept, message)
		} else {
			clear(message.body)
		}
	} else {
		// Validate IDs oldest first, but preserve wire order for application/FSM
		// dispatch. In a cold window the container itself is newer than its
		// children; recording it first would reject every contained message.
		order := make([]int, len(messages))
		keep := make([]bool, len(messages))
		for i := range order {
			order[i] = i
		}
		slices.SortFunc(order, func(a, b int) int {
			if messages[a].id < messages[b].id {
				return -1
			}
			if messages[a].id > messages[b].id {
				return 1
			}
			return a - b
		})
		for _, i := range order {
			message := messages[i]
			keep[i] = validServerID(message.id, serverNow) && x.received.remember(message.id)
		}
		for i, message := range messages {
			if keep[i] {
				kept = append(kept, message)
			} else {
				clear(message.body)
			}
		}
	}
	// Container identifiers are newer than their contained identifiers. Remember
	// the envelope after its contents so a cold window accepts contained events.
	x.received.remember(id)
	frame.messages = kept
	return frame, nil
}

func (x *EncryptedSession) clockCorrection(body []byte) bool {
	if len(body) != 20 || binary.LittleEndian.Uint32(body) != 0xa7eff811 {
		return false
	}
	code := binary.LittleEndian.Uint32(body[16:20])
	rejected := binary.LittleEndian.Uint64(body[4:12])
	return (code == 16 || code == 17) && rejected&3 == 0 && x.sent.contains(rejected)
}

func frameBodies(frame *incomingFrame) [][]byte {
	out := make([][]byte, len(frame.messages))
	for i, message := range frame.messages {
		out[i] = message.body
	}
	return out
}

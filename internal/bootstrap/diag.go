package bootstrap

import (
	"sync"
	"time"
)

const diagRingCapacity = 128

// FrameDiag captures bounded, secret-free wire metadata for a single frame
// event after transport framing or upon read/transport error. It never records
// auth keys, salts, session IDs, or user payload bytes.
type FrameDiag struct {
	Seq           uint64
	ElapsedMs     int64
	Direction     string // "out", "in", "err"
	Constructor   uint32
	MsgIDDelta    int64
	MsgIDMod4     uint8
	SeqNo         uint32
	BodyLen       int
	PlainLen      int
	CipherLen     int
	FramedLen     int
	SaltGen       uint32
	TransportCode int32
	Err           string
}

type diagRing struct {
	mu        sync.Mutex
	started   time.Time
	seq       uint64
	lastOutID uint64
	lastInID  uint64
	entries   [diagRingCapacity]FrameDiag
	head      int
	count     int
}

func newDiagRing() *diagRing {
	return &diagRing{started: time.Now()}
}

func (r *diagRing) record(entry FrameDiag, msgID uint64) {
	if r == nil {
		return
	}
	r.mu.Lock()
	r.seq++
	entry.Seq = r.seq
	if !r.started.IsZero() {
		entry.ElapsedMs = time.Since(r.started).Milliseconds()
	}
	if msgID != 0 {
		entry.MsgIDMod4 = uint8(msgID & 3)
		if entry.Direction == "out" {
			if r.lastOutID != 0 {
				entry.MsgIDDelta = int64(msgID) - int64(r.lastOutID)
			}
			r.lastOutID = msgID
		} else if entry.Direction == "in" {
			if r.lastInID != 0 {
				entry.MsgIDDelta = int64(msgID) - int64(r.lastInID)
			}
			r.lastInID = msgID
		}
	}
	r.entries[r.head] = entry
	r.head = (r.head + 1) % diagRingCapacity
	if r.count < diagRingCapacity {
		r.count++
	}
	r.mu.Unlock()
}

func (r *diagRing) snapshot() []FrameDiag {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.count == 0 {
		return nil
	}
	out := make([]FrameDiag, r.count)
	start := (r.head - r.count + diagRingCapacity) % diagRingCapacity
	for i := 0; i < r.count; i++ {
		out[i] = r.entries[(start+i)%diagRingCapacity]
	}
	return out
}

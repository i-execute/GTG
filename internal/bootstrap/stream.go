package bootstrap

import (
	"context"
	"encoding/binary"
	"errors"
	"sync"
	"time"
)

var ErrStreamClosed = errors.New("gtg: receive stream closed")
var ErrStreamOverflow = errors.New("gtg: receive stream capacity exceeded")
var ErrRPCBackpressure = errors.New("gtg: outbound RPC capacity exceeded")

const (
	maxPendingRPCs   = 128
	maxAckBatchSize  = 64
	maxAckQueueLimit = 4096
)

type streamReply struct {
	body  []byte
	retry bool
}

// streamWrite holds an unsealed outbound request. Sealing happens strictly
// inside the single writer goroutine right before socket transmission so:
//   - msg_id / seq_no allocation order matches TCP wire order 1:1,
//   - salt/clock updates from bad_server_salt / bad_msg_notification apply
//     immediately as a control barrier to every queued outbound frame, and
//   - requests cancelled while queued are dropped without consuming seq_no.
type streamWrite struct {
	body      []byte
	content   bool
	reply     chan streamReply
	id        uint64
	abandoned bool
}

// Stream owns one reader and one writer. No network I/O holds the session state
// mutex. Incoming overflow terminates the stream explicitly; outbound
// pressure rejects only the new request. RPC cancellation removes its waiter without interrupting
// other packets on the socket.
type Stream struct {
	session        *EncryptedSession
	connection     *Connection
	mu             sync.Mutex
	err            error
	done           chan struct{}
	writes         chan *streamWrite
	events         chan []byte
	discardUpdates bool
	pending        map[uint64]chan streamReply
	inflight       int
	ackMu          sync.Mutex
	pendingAcks    []uint64
	ackNotify      chan struct{}
	wg             sync.WaitGroup
}

func (x *EncryptedSession) StartStream(capacity int) (*Stream, error) {
	return x.startStream(capacity, false)
}

func (x *EncryptedSession) StartRPCOnlyStream(capacity int) (*Stream, error) {
	return x.startStream(capacity, true)
}

func (x *EncryptedSession) startStream(capacity int, discardUpdates bool) (*Stream, error) {
	if x == nil || capacity < 1 || capacity > 65536 {
		return nil, ErrEncrypted
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.stream.Load() != nil || x.connection == nil || x.box == nil {
		return nil, ErrEncrypted
	}
	if err := x.connection.SetDeadline(time.Time{}); err != nil {
		return nil, err
	}
	s := &Stream{
		session:        x,
		discardUpdates: discardUpdates,
		connection:     x.connection,
		done:           make(chan struct{}),
		writes:         make(chan *streamWrite, maxPendingRPCs),
		events:         make(chan []byte, capacity),
		pending:        make(map[uint64]chan streamReply),
		ackNotify:      make(chan struct{}, 1),
	}
	s.wg.Add(2)
	x.stream.Store(s)
	go s.reader()
	go s.writer()
	return s, nil
}

func (s *Stream) fail(err error) {
	s.mu.Lock()
	if s.err != nil {
		s.mu.Unlock()
		return
	}
	s.err = err
	close(s.done)
	s.mu.Unlock()
	// Close only the raw socket here. Destroy transport/crypto state after both
	// workers have stopped, in EncryptedSession.Close.
	_ = s.connection.connection.Close()
}

func (s *Stream) terminal() error       { s.mu.Lock(); defer s.mu.Unlock(); return s.err }
func (s *Stream) Done() <-chan struct{} { return s.done }

func (s *Stream) Close() {
	if s == nil {
		return
	}
	s.fail(ErrStreamClosed)
	s.wg.Wait()
	for body := range s.events {
		clear(body)
	}
	s.ackMu.Lock()
	clear(s.pendingAcks)
	s.pendingAcks = nil
	s.ackMu.Unlock()
}

func (s *Stream) Next(ctx context.Context) ([]byte, error) {
	if ctx == nil {
		return nil, ErrEncrypted
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case body, ok := <-s.events:
		if !ok {
			return nil, s.terminal()
		}
		return body, nil
	}
}

func (s *Stream) enqueue(body []byte, content, wait bool) (*streamWrite, error) {
	if len(body) < 4 || len(body)&3 != 0 || len(body) > 1<<20 {
		return nil, ErrEncrypted
	}
	select {
	case <-s.done:
		return nil, s.terminal()
	default:
	}
	owned := borrowBytes(len(body))
	copy(owned, body)
	req := &streamWrite{body: owned, content: content}
	if wait {
		req.reply = make(chan streamReply, 1)
	}
	s.mu.Lock()
	if s.err != nil {
		err := s.err
		s.mu.Unlock()
		releaseBytes(owned)
		return nil, err
	}
	if wait {
		if s.inflight >= maxPendingRPCs {
			s.mu.Unlock()
			releaseBytes(owned)
			return nil, ErrRPCBackpressure
		}
		s.inflight++
	}
	select {
	case s.writes <- req:
		s.mu.Unlock()
		return req, nil
	default:
		if wait {
			s.inflight--
		}
		s.mu.Unlock()
		releaseBytes(owned)
		return nil, ErrRPCBackpressure
	}
}

func (s *Stream) finishWaiter(req *streamWrite) uint64 {
	s.mu.Lock()
	req.abandoned = true
	id := req.id
	if id != 0 {
		delete(s.pending, id)
	}
	if req.reply != nil {
		if s.inflight > 0 {
			s.inflight--
		}
		select {
		case value := <-req.reply:
			clear(value.body)
		default:
		}
	}
	s.mu.Unlock()
	return id
}

func (s *Stream) queueAcks(ids []uint64) error {
	if len(ids) == 0 {
		return nil
	}
	s.ackMu.Lock()
	if len(s.pendingAcks)+len(ids) > maxAckQueueLimit {
		s.ackMu.Unlock()
		return ErrStreamOverflow
	}
	s.pendingAcks = append(s.pendingAcks, ids...)
	s.ackMu.Unlock()
	select {
	case s.ackNotify <- struct{}{}:
	default:
	}
	return nil
}

func (s *Stream) popAckBatch() ([]uint64, bool) {
	s.ackMu.Lock()
	defer s.ackMu.Unlock()
	if len(s.pendingAcks) == 0 {
		return nil, false
	}
	n := len(s.pendingAcks)
	if n > maxAckBatchSize {
		n = maxAckBatchSize
	}
	batch := make([]uint64, n)
	copy(batch, s.pendingAcks[:n])
	remaining := copy(s.pendingAcks, s.pendingAcks[n:])
	clear(s.pendingAcks[remaining:])
	s.pendingAcks = s.pendingAcks[:remaining]
	return batch, remaining > 0
}

func (s *Stream) exchange(ctx context.Context, body []byte) (uint64, [][]byte, error) {
	return s.exchangeMode(ctx, body, true)
}

func (s *Stream) exchangeMode(ctx context.Context, body []byte, contentRelated bool) (uint64, [][]byte, error) {
	if ctx == nil || len(body) < 4 {
		return 0, nil, ErrEncrypted
	}
	if deadline, ok := ctx.Deadline(); !ok || deadline.After(time.Now().Add(30*time.Second)) {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
	}
	var lastServiceCode int32
	for attempt := 0; attempt < maxServiceAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return 0, nil, err
		}
		req, err := s.enqueue(body, contentRelated, true)
		if err != nil {
			return 0, nil, err
		}
		var value streamReply
		select {
		case value = <-req.reply:
		case <-ctx.Done():
			id := s.finishWaiter(req)
			return id, nil, ctx.Err()
		case <-s.done:
			select {
			case value = <-req.reply:
			default:
				id := s.finishWaiter(req)
				return id, nil, s.terminal()
			}
		}
		id := s.finishWaiter(req)
		if value.retry {
			lastServiceCode = int32(binary.LittleEndian.Uint32(value.body[16:20]))
			clear(value.body)
			continue
		}
		return id, [][]byte{value.body}, nil
	}
	return 0, nil, serviceRetryFailure(lastServiceCode)
}

func (s *Stream) Exchange(ctx context.Context, body []byte) (uint64, [][]byte, error) {
	return s.exchange(ctx, body)
}

func (s *Stream) Ping(ctx context.Context, id uint64) error {
	if id == 0 {
		return ErrEncrypted
	}
	body := make([]byte, 16)
	binary.LittleEndian.PutUint32(body, constructorPingDelayDisconnect)
	binary.LittleEndian.PutUint64(body[4:], id)
	binary.LittleEndian.PutUint32(body[12:], 30)
	defer clear(body)
	_, messages, err := s.exchange(ctx, body)
	defer clearMessages(messages)
	if err != nil {
		return err
	}
	for _, message := range messages {
		if containsPong(message, id) {
			return nil
		}
	}
	return ErrEncrypted
}

func (s *Stream) writeOne(req *streamWrite) error {
	consumed := false
	defer func() {
		if !consumed {
			releaseBytes(req.body)
		}
		req.body = nil
	}()
	// Drop cancelled queued requests before touching msg_id / seq_no so we
	// never create sequence gaps or transmit stale work.
	s.mu.Lock()
	if s.err != nil {
		err := s.err
		s.mu.Unlock()
		return err
	}
	if req.abandoned {
		s.mu.Unlock()
		return nil
	}
	s.mu.Unlock()

	// Seal with the latest salt and clock offset right before writing to wire.
	s.session.mu.Lock()
	consumed = true
	meta, packet, err := s.session.sealMessageMeta(req.body, req.content)
	s.session.mu.Unlock()
	if err != nil {
		return err
	}
	defer releaseBytes(packet)

	// Register waiter BEFORE writing packet so an immediate server reply can
	// always find its pending channel. Once sealed, the packet MUST be written
	// to preserve seq_no continuity even if the caller just abandoned waiting.
	s.mu.Lock()
	if s.err != nil {
		err := s.err
		s.mu.Unlock()
		return err
	}
	req.id = meta.id
	if !req.abandoned && req.reply != nil {
		s.pending[meta.id] = req.reply
	}
	s.mu.Unlock()

	framedLen, err := s.connection.WritePacketTracked(packet)
	if s.session.diag != nil {
		entry := FrameDiag{
			Direction:   "out",
			Constructor: meta.ctor,
			SeqNo:       meta.seqNo,
			BodyLen:     meta.bodyLen,
			PlainLen:    meta.plainLen,
			CipherLen:   len(packet),
			FramedLen:   framedLen,
			SaltGen:     meta.saltGen,
		}
		if err != nil {
			entry.Err = err.Error()
		}
		s.session.diag.record(entry, meta.id)
	}
	return err
}

func (s *Stream) writeBatch(reqs []*streamWrite) error {
	type sealedWrite struct {
		req    *streamWrite
		meta   sealedMeta
		packet []byte
	}
	seals := make([]sealedWrite, 0, len(reqs))
	defer func() {
		for _, req := range reqs {
			if req.body != nil {
				releaseBytes(req.body)
				req.body = nil
			}
		}
		for _, item := range seals {
			releaseBytes(item.packet)
		}
	}()
	s.mu.Lock()
	if s.err != nil {
		err := s.err
		s.mu.Unlock()
		return err
	}
	for _, req := range reqs {
		if req.body != nil && !req.abandoned {
			seals = append(seals, sealedWrite{req: req})
		}
	}
	s.mu.Unlock()
	if len(seals) == 0 {
		return nil
	}
	s.session.mu.Lock()
	for i := range seals {
		req := seals[i].req
		meta, packet, err := s.session.sealMessageMeta(req.body, req.content)
		req.body = nil
		if err != nil {
			s.session.mu.Unlock()
			return err
		}
		seals[i].meta = meta
		seals[i].packet = packet
	}
	s.session.mu.Unlock()
	packets := make([][]byte, len(seals))
	for index := range seals {
		packets[index] = seals[index].packet
	}
	s.mu.Lock()
	if s.err != nil {
		err := s.err
		s.mu.Unlock()
		return err
	}
	for index := range seals {
		item := &seals[index]
		item.req.id = item.meta.id
		if !item.req.abandoned && item.req.reply != nil {
			s.pending[item.meta.id] = item.req.reply
		}
	}
	s.mu.Unlock()
	counts, err := s.connection.WritePacketsTracked(packets)
	if s.session.diag != nil {
		for index := range seals {
			item := &seals[index]
			framedLen := 0
			if index < len(counts) {
				framedLen = counts[index]
			}
			entry := FrameDiag{
				Direction:   "out",
				Constructor: item.meta.ctor,
				SeqNo:       item.meta.seqNo,
				BodyLen:     item.meta.bodyLen,
				PlainLen:    item.meta.plainLen,
				CipherLen:   len(item.packet),
				FramedLen:   framedLen,
				SaltGen:     item.meta.saltGen,
			}
			if err != nil {
				entry.Err = err.Error()
			}
			s.session.diag.record(entry, item.meta.id)
		}
	}
	return err
}

func (s *Stream) flushAcks() error {
	for {
		batch, more := s.popAckBatch()
		if len(batch) == 0 {
			return nil
		}
		ackBody := acknowledgement(batch)
		if ackBody == nil {
			if !more {
				return nil
			}
			continue
		}
		if err := s.writeOne(&streamWrite{body: ackBody, content: false}); err != nil {
			return err
		}
		if !more {
			return nil
		}
	}
}

func (s *Stream) writer() {
	defer s.wg.Done()
	var batchBuf []*streamWrite
	defer func() {
		for {
			select {
			case req := <-s.writes:
				releaseBytes(req.body)
			default:
				return
			}
		}
	}()
	for {
		select {
		case <-s.done:
			return
		case <-s.ackNotify:
			if err := s.flushAcks(); err != nil {
				s.fail(err)
				return
			}
		case req := <-s.writes:
			batch := append(batchBuf[:0], req)
			for len(batch) < 32 {
				select {
				case more := <-s.writes:
					batch = append(batch, more)
				default:
					goto sealed
				}
			}
		sealed:
			var err error
			if len(batch) == 1 {
				err = s.writeOne(batch[0])
			} else {
				err = s.writeBatch(batch)
			}
			if err != nil {
				s.fail(err)
				return
			}
			clear(batch)
			batchBuf = batch[:0]
		}
	}
}

func (s *Stream) reader() {
	defer s.wg.Done()
	defer close(s.events)
	for {
		packet, err := s.connection.ReadPacket()
		if err != nil {
			s.session.mu.Lock()
			s.session.recordReadError(err)
			s.session.mu.Unlock()
			s.fail(err)
			return
		}
		if len(packet) < 24 {
			clear(packet)
			continue
		} // Transport quick acknowledgement.
		packet = encryptedTransportPacket(packet, s.connection.transport)
		s.session.mu.Lock()
		frame, err := s.session.decodeIncoming(packet)
		if err != nil {
			s.session.recordReadError(err)
		}
		s.session.mu.Unlock()
		clear(packet)
		if err != nil {
			s.fail(err)
			return
		}
		if frame == nil {
			continue
		}
		messages := frame.messages
		// Adopt service salts BEFORE queuing ACKs or waking retry waiters.
		// Because sealing happens inside writer(), every subsequent frame will
		// automatically use the updated salt and clock offset.
		s.session.mu.Lock()
		for _, message := range messages {
			s.session.acceptService([][]byte{message.body})
		}
		s.session.mu.Unlock()
		if len(frame.acks) > 0 {
			if err = s.queueAcks(frame.acks); err != nil {
				clearIncoming(messages)
				s.fail(err)
				return
			}
		}
		for i, message := range messages {
			if err = s.route(message.body); err != nil {
				clearIncoming(messages[i:])
				s.fail(err)
				return
			}
		}
	}
}

func (s *Stream) route(body []byte) error {
	ctor := binary.LittleEndian.Uint32(body)
	retry, rejected := retryService(body)
	id := responseRequestID(body)
	if retry {
		id = rejected
	}
	if id != 0 {
		s.mu.Lock()
		if pending := s.pending[id]; pending != nil {
			select {
			case pending <- streamReply{body: body, retry: retry}:
				body = nil
			default:
			}
		}
		s.mu.Unlock()
		clear(body)
		return nil
	}
	if s.discardUpdates {
		clear(body)
		return nil
	}
	switch ctor {
	case 0xedab447b, 0xa7eff811, 0x9ec20908, 0x62d6b459, 0xae500895, constructorRPCResult, constructorPong:
		clear(body)
		return nil
	}
	select {
	case s.events <- body:
		return nil
	default:
		return ErrStreamOverflow
	}
}

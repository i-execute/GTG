package client

import (
	"context"
	"fmt"
	"io"
	"sync"

	"github.com/i-execute/GTG/core"
)

type cdnOrderedSink struct {
	mu      sync.Mutex
	wake    chan struct{}
	next    int64
	step    int
	limit   int64
	written int64
	hash    core.CDNFileHash
	pending []byte
	lookup  func(int64) (core.CDNFileHash, error)
	dst     io.WriterAt
	decrypt func([]byte) error
}

func (s *cdnOrderedSink) accept(ctx context.Context, offset int64, p []byte) (int64, error) {
	s.mu.Lock()
	for offset != s.next {
		if offset < s.next {
			s.mu.Unlock()
			return 0, fmt.Errorf("%w: repeated CDN offset %d", ErrTransfer, offset)
		}
		if s.wake == nil {
			s.wake = make(chan struct{})
		}
		wake := s.wake
		s.mu.Unlock()
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-wake:
		}
		s.mu.Lock()
	}
	s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if len(p) > 0 && offset != s.written+int64(len(s.pending)) {
		return 0, fmt.Errorf("%w: non-contiguous CDN data at offset %d", ErrTransfer, offset)
	}
	begin := s.written
	if err := s.consume(ctx, p); err != nil {
		return 0, err
	}
	done := s.written - begin
	s.mu.Lock()
	s.next += int64(s.step)
	if s.wake != nil {
		close(s.wake)
		s.wake = nil
	}
	s.mu.Unlock()
	return done, nil
}

func (s *cdnOrderedSink) consume(ctx context.Context, p []byte) error {
	for len(p) > 0 {
		if len(s.pending) == 0 {
			expected, err := s.lookup(s.written)
			if err != nil {
				return err
			}
			if expected.Offset != s.written || expected.Limit <= 0 || int64(expected.Limit) > s.limit {
				return fmt.Errorf("%w: invalid or over-budget CDN hash range at offset %d", ErrTransfer, s.written)
			}
			s.hash = expected
			if cap(s.pending) < expected.Limit {
				s.pending = make([]byte, 0, expected.Limit)
			}
		}
		n := min(len(p), s.hash.Limit-len(s.pending))
		s.pending = append(s.pending, p[:n]...)
		p = p[n:]
		if len(s.pending) == s.hash.Limit {
			err := s.commitRange(ctx, s.pending)
			clear(s.pending)
			s.pending = s.pending[:0]
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *cdnOrderedSink) commitRange(ctx context.Context, p []byte) error {
	if err := s.decrypt(p); err != nil {
		return fmt.Errorf("%w: CDN data at offset %d: %w", ErrTransfer, s.written, err)
	}
	if err := core.VerifyCDNPart(s.hash, p); err != nil {
		return fmt.Errorf("%w: offset %d limit %d", ErrCDNHashMismatch, s.hash.Offset, s.hash.Limit)
	}
	if err := writeDownloadPart(ctx, s.dst, p, s.written); err != nil {
		return err
	}
	s.written += int64(len(p))
	return nil
}

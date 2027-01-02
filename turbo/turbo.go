package turbo

import (
	"context"
	"errors"
	"math"
	"sync"
	"time"
)

var (
	ErrSize             = errors.New("gtg turbo: size mismatch")
	ErrLanes            = errors.New("gtg turbo: lanes rejected")
	ErrFloodWait        = errors.New("gtg turbo: flood wait exceeds limit")
	ErrRetryNeedsChange = errors.New("gtg turbo: request or authorization must change before retry")
	ErrPart             = errors.New("gtg turbo: part rejected")
)

type FloodError struct {
	Wait time.Duration
}

func (f FloodError) Error() string { return "gtg turbo: flood wait" }

type MigrateError struct {
	DC int32
}

func (m MigrateError) Error() string { return "gtg turbo: file migrate" }

type FileClient interface {
	SavePart(ctx context.Context, fileID int64, part int32, data []byte) error
	ReadPart(ctx context.Context, ref []byte, offset int64, limit int32) ([]byte, error)
	Close() error
}

type UploadPart struct {
	FileID            int64
	Index, TotalParts int32
	FileSize          int64
	Data              []byte
}

type SizedPartUploader interface {
	SaveSizedPart(context.Context, UploadPart) error
}

type Dialer interface {
	DialFileDC(ctx context.Context, dc int32) (FileClient, error)
}

type Options struct {
	Lanes          int
	PartSize       int32
	MaxFlood       time.Duration
	MaxRetries     int
	MaxResultBytes int64
	Progress       func(done, total int64)
}

type Summary struct {
	Parts    int32
	Lanes    int
	SHA256   [32]byte
	Uploaded int64
	Elapsed  time.Duration
}

const (
	DefaultPartSize = 256 * 1024
	MaxLanes        = 8
	minPartSize     = 1024
	maxPartSize     = 512 * 1024
)

func transferPlan(size int64, partSize int32, want int) (int32, int, error) {
	if size < 0 {
		return 0, 0, ErrSize
	}
	if partSize < minPartSize || partSize > maxPartSize {
		return 0, 0, ErrLanes
	}
	if size == 0 {
		return 0, 0, nil
	}
	parts := 1 + (size-1)/int64(partSize)
	if parts > math.MaxInt32 {
		return 0, 0, ErrSize
	}
	if want <= 0 {
		want = int((parts + 3) / 4)
	}
	return int32(parts), max(1, min(want, MaxLanes, int(parts))), nil
}

type laneState struct {
	client FileClient
	bad    bool
}

func runLanes(ctx context.Context, dialer Dialer, dc int32, lanes int, work func(context.Context, *laneState) error) error {
	group, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	var states []*laneState
	closeOpened := func() {
		for _, state := range states {
			_ = state.client.Close()
		}
	}
	for i := 0; i < lanes; i++ {
		if err := context.Cause(group); err != nil {
			closeOpened()
			return err
		}
		lane, err := dialer.DialFileDC(group, dc)
		if lane != nil {
			states = append(states, &laneState{client: lane})
		}
		if cause := context.Cause(group); cause != nil {
			closeOpened()
			return cause
		}
		if err != nil {
			closeOpened()
			return err
		}
		if lane == nil {
			closeOpened()
			return ErrLanes
		}
	}
	var wg sync.WaitGroup
	for _, state := range states {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer state.client.Close()
			if err := work(group, state); err != nil {
				cancel(err)
			}
		}()
	}
	wg.Wait()
	return context.Cause(group)
}

func floodDelay(err error) (time.Duration, bool) {
	var value FloodError
	if errors.As(err, &value) {
		return value.Wait, true
	}
	var ptr *FloodError
	if errors.As(err, &ptr) && ptr != nil {
		return ptr.Wait, true
	}
	return 0, false
}

func fileMigration(err error) (int32, bool) {
	var value MigrateError
	if errors.As(err, &value) {
		return value.DC, true
	}
	var ptr *MigrateError
	if errors.As(err, &ptr) && ptr != nil {
		return ptr.DC, true
	}
	return 0, false
}

func retry(ctx context.Context, options Options, state *laneState, run func() error) error {
	delay := 50 * time.Millisecond
	for attempt := 0; ; attempt++ {
		if err := context.Cause(ctx); err != nil {
			return err
		}
		err := run()
		if err == nil {
			return nil
		}
		wait, flood := floodDelay(err)
		_, migrate := fileMigration(err)
		switch {
		case flood:
			if wait <= 0 || wait > options.MaxFlood || attempt >= options.MaxRetries {
				return errors.Join(ErrFloodWait, err)
			}
			if err := sleepContext(ctx, wait); err != nil {
				return err
			}
		case migrate:
			state.bad = true
			return err
		case errors.Is(err, ErrRetryNeedsChange) || errors.Is(err, ErrPart) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded):
			return err
		default:
			if attempt >= options.MaxRetries {
				return err
			}
			if err := sleepContext(ctx, delay); err != nil {
				return err
			}
			delay *= 2
		}
	}
}

func sleepContext(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

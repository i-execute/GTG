package runtime

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/i-execute/GTG/internal/durablefile"
)

type OffsetStore interface {
	LoadOffset(context.Context) (int64, bool, error)
	SaveOffset(context.Context, int64) error
}

type TimedOffsetStore interface {
	OffsetStore
	LoadOffsetWithTime(context.Context) (offset int64, savedAt time.Time, exists bool, err error)
}

type FileOffsetStore struct{ path string }

func NewFileOffsetStore(path string) (*FileOffsetStore, error) {
	if path == "" || path != filepath.Clean(path) || filepath.Base(path) == "." || filepath.Base(path) == ".." {
		return nil, ErrClient
	}
	return &FileOffsetStore{path: path}, nil
}

func (s *FileOffsetStore) LoadOffset(ctx context.Context) (int64, bool, error) {
	n, _, ok, err := s.LoadOffsetWithTime(ctx)
	return n, ok, err
}

func (s *FileOffsetStore) LoadOffsetWithTime(ctx context.Context) (int64, time.Time, bool, error) {
	if s == nil || ctx == nil || s.path == "" {
		return 0, time.Time{}, false, ErrClient
	}
	if err := ctx.Err(); err != nil {
		return 0, time.Time{}, false, err
	}
	f, err := os.Open(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, time.Time{}, false, nil
	}
	if err != nil {
		return 0, time.Time{}, false, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, 32))
	if err != nil {
		return 0, time.Time{}, false, err
	}
	digits := strings.TrimSuffix(string(raw), "\n")
	n, err := strconv.ParseInt(digits, 10, 64)
	if err != nil || n < 0 || digits != strconv.FormatInt(n, 10) {
		return 0, time.Time{}, false, ErrClient
	}
	info, err := f.Stat()
	if err != nil {
		return 0, time.Time{}, false, err
	}
	return n, info.ModTime(), true, nil
}

func (s *FileOffsetStore) SaveOffset(ctx context.Context, n int64) error {
	if s == nil || ctx == nil || s.path == "" || n < 0 {
		return ErrClient
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	dir := filepath.Dir(s.path)
	f, err := os.CreateTemp(dir, ".gtg-offset-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, err = f.WriteString(strconv.FormatInt(n, 10) + "\n"); err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return durablefile.Publish(tmp, s.path)
}

func WithOffsetStore(store OffsetStore) ClientOption {
	return func(c *clientConfig) error {
		if store == nil {
			return ErrClient
		}
		c.offsetStore = store
		return nil
	}
}

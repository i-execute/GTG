package vault

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

var ErrVaultLocked = errors.New("vault: session is already locked by another process (AUTH_KEY_DUPLICATED guard)")

type FileLock struct {
	path    string
	file    *os.File
	guarded bool
	once    sync.Once
	err     error
}

func Acquire(vaultPath string) (*FileLock, error) {
	if err := os.MkdirAll(filepath.Dir(vaultPath), 0o700); err != nil {
		return nil, err
	}
	return acquireProcessLock(vaultPath + ".proc.lock")
}

func acquireLegacyProcessLock(lockPath string) (*FileLock, error) {
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return nil, fmt.Errorf("%w: %s", ErrVaultLocked, lockPath)
		}
		return nil, err
	}
	_, _ = fmt.Fprintf(f, "pid=%d\n", os.Getpid())
	_ = f.Sync()
	return &FileLock{path: lockPath, file: f}, nil
}

func (l *FileLock) Release() error {
	if l == nil || l.file == nil {
		return nil
	}
	l.once.Do(func() {
		info, err := l.file.Stat()
		if !l.guarded {
			if e := l.file.Close(); err == nil {
				err = e
			}
		}
		current, currentErr := os.Lstat(l.path)
		switch {
		case err != nil:
			l.err = err
		case errors.Is(currentErr, os.ErrNotExist):
		case currentErr != nil:
			l.err = currentErr
		case !os.SameFile(info, current):
			l.err = ErrVaultLocked
		default:
			l.err = os.Remove(l.path)
		}
		if l.guarded {
			if closeErr := l.file.Close(); l.err == nil {
				l.err = closeErr
			}
		}
	})
	return l.err
}

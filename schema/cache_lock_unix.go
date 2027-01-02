//go:build !windows

package schema

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
)

// Hold a shared or exclusive lock across all three files. The directory
// itself is stable while atomicWrite replaces individual files.
func lockCacheContext(ctx context.Context, dir string, write bool) (*os.File, error) {
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	mode := syscall.LOCK_SH
	if write {
		mode = syscall.LOCK_EX
	}
	if ctx.Done() != nil {
		mode |= syscall.LOCK_NB
	}
	err = retryCacheLock(ctx, func() (bool, error) {
		for {
			e := syscall.Flock(int(f.Fd()), mode)
			if e == syscall.EINTR {
				if ctx.Err() != nil {
					return false, ctx.Err()
				}
				continue
			}
			if e == syscall.EWOULDBLOCK || e == syscall.EAGAIN {
				return true, nil
			}
			return false, e
		}
	})
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func lockStoreRefresh(ctx context.Context, lock string) (*os.File, error) {
	return lockCacheContext(ctx, filepath.Dir(lock), true)
}

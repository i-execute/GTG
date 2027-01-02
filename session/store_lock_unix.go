//go:build linux || darwin || freebsd || netbsd || openbsd || dragonfly

package session

import (
	"errors"
	"os"
	"syscall"
	"time"
)

func withStoreDiskLock(path string, run func() error) error {
	return withUnixStoreLock(path, time.Now().Add(storeLockWait), run)
}

func withUnixStoreLock(path string, deadline time.Time, run func() error) error {
	marker := path + ".lock"
	guard := marker + ".guard"
	f, err := os.OpenFile(guard, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0600)
	if err != nil {
		return ErrStore
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() != 0 || info.Mode().Perm()&0077 != 0 {
		return ErrStore
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Uid != uint32(os.Geteuid()) {
		return ErrStore
	}
	for {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			break
		}
		if errors.Is(err, syscall.EINTR) && time.Now().Before(deadline) {
			continue
		}
		if errors.Is(err, syscall.ENOSYS) || errors.Is(err, syscall.EOPNOTSUPP) {
			return withLegacyStoreLock(path, run)
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) || !waitStoreLock(deadline) {
			return ErrStore
		}
	}
	for {
		current, e := os.Lstat(guard)
		if e != nil || !os.SameFile(info, current) {
			return ErrStore
		}
		err = os.Link(guard, marker)
		if err != nil && !errors.Is(err, os.ErrExist) {
			if errors.Is(err, syscall.ENOSYS) || errors.Is(err, syscall.EOPNOTSUPP) || errors.Is(err, syscall.EPERM) {
				return withLegacyStoreLock(path, run)
			}
			return ErrStore
		}
		alias, e := os.Lstat(marker)
		if e == nil && os.SameFile(info, alias) {
			defer func() {
				if a, e := os.Lstat(marker); e == nil && os.SameFile(info, a) {
					_ = os.Remove(marker)
				}
			}()
			return run()
		}
		if err == nil || (e != nil && !errors.Is(e, os.ErrNotExist)) || !waitStoreLock(deadline) {
			return ErrStore
		}
	}
}

func waitStoreLock(deadline time.Time) bool {
	d := time.Until(deadline)
	if d <= 0 {
		return false
	}
	time.Sleep(min(storeLockInterval, d))
	return true
}

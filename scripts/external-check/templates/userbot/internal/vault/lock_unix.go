//go:build linux || darwin || freebsd || netbsd || openbsd || dragonfly

package vault

import (
	"errors"
	"os"
	"syscall"
)

func acquireProcessLock(marker string) (*FileLock, error) {
	guard := marker + ".guard"
	f, err := os.OpenFile(guard, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0600)
	if err != nil {
		return nil, err
	}
	retained := false
	defer func() {
		if !retained {
			_ = f.Close()
		}
	}()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() != 0 || info.Mode().Perm()&0077 != 0 {
		return nil, ErrVaultLocked
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Uid != uint32(os.Geteuid()) {
		return nil, ErrVaultLocked
	}
	for {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if !errors.Is(err, syscall.EINTR) {
			break
		}
	}
	if errors.Is(err, syscall.ENOSYS) || errors.Is(err, syscall.EOPNOTSUPP) {
		return acquireLegacyProcessLock(marker)
	}
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return nil, ErrVaultLocked
	}
	if err != nil {
		return nil, err
	}
	current, err := os.Lstat(guard)
	if err != nil {
		return nil, err
	}
	if !os.SameFile(info, current) {
		return nil, ErrVaultLocked
	}
	err = os.Link(guard, marker)
	if err != nil && !errors.Is(err, os.ErrExist) {
		if errors.Is(err, syscall.ENOSYS) || errors.Is(err, syscall.EOPNOTSUPP) || errors.Is(err, syscall.EPERM) {
			return acquireLegacyProcessLock(marker)
		}
		return nil, err
	}
	alias, err := os.Lstat(marker)
	if err != nil || !os.SameFile(info, alias) {
		return nil, ErrVaultLocked
	}
	retained = true
	return &FileLock{path: marker, file: f, guarded: true}, nil
}

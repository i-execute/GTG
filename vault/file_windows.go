//go:build windows

package vault

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/i-execute/GTG/internal/pathlock"
)

var filePathLocks pathlock.Registry

func withFileLock(path string, exclusive bool, fn func() error) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	release := filePathLocks.Acquire(path)
	defer release()
	deadline := time.Now().Add(10 * time.Second)
	for {
		lock, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err == nil {
			_ = lock.Close()
			defer os.Remove(path + ".lock")
			return fn()
		}
		retryable := errors.Is(err, os.ErrExist) || errors.Is(err, os.ErrPermission)
		if !retryable || time.Now().After(deadline) {
			return err
		}
		time.Sleep(25 * time.Millisecond)
	}
}

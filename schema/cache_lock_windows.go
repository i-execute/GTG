package schema

import (
	"context"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// A stable lock file survives atomic replacement of the bundle files.
// Closing the handle releases the byte-range lock even on process exit.
func lockCacheContext(ctx context.Context, dir string, write bool) (*os.File, error) {
	return lockSchemaFile(ctx, filepath.Join(dir, "schema.lock"), write)
}

func lockStoreRefresh(ctx context.Context, lock string) (*os.File, error) {
	return lockSchemaFile(ctx, lock+".gtg-refresh.lock", true)
}

func lockSchemaFile(ctx context.Context, path string, write bool) (*os.File, error) {
	var flags uint32
	if write {
		flags = windows.LOCKFILE_EXCLUSIVE_LOCK
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDONLY, 0600)
	if err != nil {
		return nil, err
	}
	if ctx.Done() != nil {
		flags |= windows.LOCKFILE_FAIL_IMMEDIATELY
	}
	err = retryCacheLock(ctx, func() (bool, error) {
		e := windows.LockFileEx(windows.Handle(f.Fd()), flags, 0, 1, 0, &windows.Overlapped{})
		if e == windows.ERROR_LOCK_VIOLATION {
			return true, nil
		}
		return false, e
	})
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

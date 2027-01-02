//go:build !(linux || darwin || freebsd || netbsd || openbsd || dragonfly)

package session

func withStoreDiskLock(path string, run func() error) error {
	return withLegacyStoreLock(path, run)
}

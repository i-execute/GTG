//go:build !(linux || darwin || freebsd || netbsd || openbsd || dragonfly)

package vault

func acquireProcessLock(path string) (*FileLock, error) { return acquireLegacyProcessLock(path) }

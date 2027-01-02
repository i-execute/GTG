//go:build unix

package secret

import "golang.org/x/sys/unix"

func lockMemory(parts ...[]byte) bool {
	ok := true
	for _, part := range parts {
		if len(part) == 0 {
			continue
		}
		if err := unix.Mlock(part); err != nil {
			ok = false
		}
	}
	return ok
}

func unlockMemory(parts ...[]byte) {
	for _, part := range parts {
		if len(part) == 0 {
			continue
		}
		_ = unix.Munlock(part)
	}
}

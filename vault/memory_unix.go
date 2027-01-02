//go:build !windows

package vault

import "golang.org/x/sys/unix"

func lockSecretMemory(data []byte) error {
	return unix.Mlock(data)
}

func unlockSecretMemory(data []byte) error {
	return unix.Munlock(data)
}

//go:build !unix

package secret

func lockMemory(parts ...[]byte) bool {
	return false
}

func unlockMemory(parts ...[]byte) {
}

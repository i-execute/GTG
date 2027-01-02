//go:build !unix

package durablefile

func syncDirectory(string) error { return nil }

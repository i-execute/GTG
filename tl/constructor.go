package tl

import (
	"hash/crc32"
	"strings"
)

func ConstructorID(declaration string) uint32 {
	value := strings.TrimSpace(declaration)
	value = strings.TrimSuffix(value, ";")
	return crc32.ChecksumIEEE([]byte(value))
}

func VerifyConstructorID(constructor uint32, declaration string) bool {
	return ConstructorID(declaration) == constructor
}

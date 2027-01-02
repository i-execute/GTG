package crypto

import (
	stdsha "crypto/sha1"
	"crypto/sha256"
	"encoding/binary"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/pbkdf2"

	"github.com/i-execute/GTG/core"
)

type aesGCM struct{}

func (aesGCM) ID() string     { return "aes-256-gcm" }
func (aesGCM) Version() int   { return 1 }
func (aesGCM) KeySize() int   { return 32 }
func (aesGCM) NonceSize() int { return 12 }

func growBuffer(dst []byte, need int) []byte {
	if cap(dst)-len(dst) >= need {
		return dst
	}
	out := make([]byte, len(dst), len(dst)+need)
	copy(out, dst)
	return out
}

func (aesGCM) Seal(dst, nonce, key, plaintext, aad []byte) ([]byte, error) {
	handle, err := core.NewGCM(key)
	if err != nil {
		return nil, err
	}
	return handle.Seal(growBuffer(dst, len(plaintext)+16), nonce, plaintext, aad)
}

func (aesGCM) Open(dst, nonce, key, ciphertext, aad []byte) ([]byte, error) {
	handle, err := core.NewGCM(key)
	if err != nil {
		return nil, err
	}
	return handle.Open(growBuffer(dst, len(ciphertext)), nonce, ciphertext, aad)
}

type argon2idKDF struct{}

func (argon2idKDF) ID() string   { return "argon2id" }
func (argon2idKDF) Version() int { return 1 }

func (argon2idKDF) Derive(password, salt, params []byte, length int) ([]byte, error) {
	if length != 32 {
		return nil, ErrEnvelope
	}
	time := uint32(1)
	memory := uint32(64 * 1024)
	threads := uint8(4)
	switch len(params) {
	case 0:
	case 9:
		time = binary.LittleEndian.Uint32(params[0:4])
		memory = binary.LittleEndian.Uint32(params[4:8])
		threads = params[8]
		if time == 0 || memory == 0 || threads == 0 {
			return nil, ErrEnvelope
		}
	default:
		return nil, ErrEnvelope
	}
	key := argon2.IDKey(password, salt, time, memory, threads, uint32(length))
	return key, nil
}

type pbkdf2KDF struct{}

func (pbkdf2KDF) ID() string   { return "pbkdf2-sha256" }
func (pbkdf2KDF) Version() int { return 1 }

func (pbkdf2KDF) Derive(password, salt, params []byte, length int) ([]byte, error) {
	iterations := uint32(600000)
	switch len(params) {
	case 0:
	case 4:
		iterations = binary.LittleEndian.Uint32(params[0:4])
		if iterations == 0 {
			return nil, ErrEnvelope
		}
	default:
		return nil, ErrEnvelope
	}
	key := pbkdf2.Key(password, salt, int(iterations), length, sha256.New)
	return key, nil
}

type sha256Hash struct{}

func (sha256Hash) ID() string   { return "sha-256" }
func (sha256Hash) Version() int { return 1 }
func (sha256Hash) Size() int    { return sha256.Size }

func (sha256Hash) Sum(data []byte) []byte {
	sum := sha256.Sum256(data)
	return append([]byte(nil), sum[:]...)
}

type sha1Hash struct{}

func (sha1Hash) ID() string   { return "sha-1" }
func (sha1Hash) Version() int { return 1 }
func (sha1Hash) Size() int    { return stdsha.Size }

func (sha1Hash) Sum(data []byte) []byte {
	sum := stdsha.Sum(data)
	return append([]byte(nil), sum[:]...)
}

func init() {
	_ = RegisterAEAD("aes-256-gcm", 1, func() (AEAD, error) { return aesGCM{}, nil })
	_ = RegisterKDF("argon2id", 1, func() (KDF, error) { return argon2idKDF{}, nil })
	_ = RegisterKDF("pbkdf2-sha256", 1, func() (KDF, error) { return pbkdf2KDF{}, nil })
	_ = RegisterHash("sha-256", 1, func() (Hash, error) { return sha256Hash{}, nil })
	_ = RegisterHash("sha-1", 1, func() (Hash, error) { return sha1Hash{}, nil })
	_ = SetDefaultAEAD("aes-256-gcm")
	_ = SetDefaultKDF("argon2id")
}

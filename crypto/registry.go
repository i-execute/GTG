package crypto

import (
	"errors"
	"sync"
)

var (
	ErrUnknownAlgorithm = errors.New("gtg crypto: unknown algorithm")
	ErrRegister         = errors.New("gtg crypto: registration rejected")
	ErrHeader           = errors.New("gtg crypto: header rejected")
	ErrDowngrade        = errors.New("gtg crypto: format downgrade refused")
	ErrEnvelope         = errors.New("gtg crypto: envelope rejected")
)

type AEAD interface {
	ID() string
	Version() int
	KeySize() int
	NonceSize() int
	Seal(dst, nonce, key, plaintext, aad []byte) ([]byte, error)
	Open(dst, nonce, key, ciphertext, aad []byte) ([]byte, error)
}

type KDF interface {
	ID() string
	Version() int
	Derive(password, salt, params []byte, length int) ([]byte, error)
}

type KEM interface {
	ID() string
	Version() int
	PublicKeySize() int
	PrivateKeySize() int
	CiphertextSize() int
	SharedSecretSize() int
	Encapsulate(publicKey []byte) (ciphertext, sharedSecret []byte, err error)
	Decapsulate(privateKey, ciphertext []byte) ([]byte, error)
}

type Hash interface {
	ID() string
	Version() int
	Size() int
	Sum(data []byte) []byte
}

type aeadFactory func() (AEAD, error)
type kdfFactory func() (KDF, error)
type kemFactory func() (KEM, error)
type hashFactory func() (Hash, error)

type aeadEntry struct {
	version int
	factory aeadFactory
}

type kdfEntry struct {
	version int
	factory kdfFactory
}

type kemEntry struct {
	version int
	factory kemFactory
}

type hashEntry struct {
	version int
	factory hashFactory
}

var registry = struct {
	mu   sync.RWMutex
	aead map[string]aeadEntry
	kdf  map[string]kdfEntry
	kem  map[string]kemEntry
	hash map[string]hashEntry
	defA string
	defK string
}{
	aead: make(map[string]aeadEntry),
	kdf:  make(map[string]kdfEntry),
	kem:  make(map[string]kemEntry),
	hash: make(map[string]hashEntry),
}

func RegisterAEAD(id string, version int, factory func() (AEAD, error)) error {
	if id == "" || version < 1 || factory == nil {
		return ErrRegister
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if _, exists := registry.aead[id]; exists {
		return ErrRegister
	}
	registry.aead[id] = aeadEntry{version: version, factory: factory}
	return nil
}

func RegisterKDF(id string, version int, factory func() (KDF, error)) error {
	if id == "" || version < 1 || factory == nil {
		return ErrRegister
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if _, exists := registry.kdf[id]; exists {
		return ErrRegister
	}
	registry.kdf[id] = kdfEntry{version: version, factory: factory}
	return nil
}

func RegisterKEM(id string, version int, factory func() (KEM, error)) error {
	if id == "" || version < 1 || factory == nil {
		return ErrRegister
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if _, exists := registry.kem[id]; exists {
		return ErrRegister
	}
	registry.kem[id] = kemEntry{version: version, factory: factory}
	return nil
}

func RegisterHash(id string, version int, factory func() (Hash, error)) error {
	if id == "" || version < 1 || factory == nil {
		return ErrRegister
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if _, exists := registry.hash[id]; exists {
		return ErrRegister
	}
	registry.hash[id] = hashEntry{version: version, factory: factory}
	return nil
}

func ResolveAEAD(id string) (AEAD, error) {
	registry.mu.RLock()
	entry, ok := registry.aead[id]
	registry.mu.RUnlock()
	if !ok {
		return nil, ErrUnknownAlgorithm
	}
	return entry.factory()
}

func ResolveKDF(id string) (KDF, error) {
	registry.mu.RLock()
	entry, ok := registry.kdf[id]
	registry.mu.RUnlock()
	if !ok {
		return nil, ErrUnknownAlgorithm
	}
	return entry.factory()
}

func ResolveKEM(id string) (KEM, error) {
	registry.mu.RLock()
	entry, ok := registry.kem[id]
	registry.mu.RUnlock()
	if !ok {
		return nil, ErrUnknownAlgorithm
	}
	return entry.factory()
}

func ResolveHash(id string) (Hash, error) {
	registry.mu.RLock()
	entry, ok := registry.hash[id]
	registry.mu.RUnlock()
	if !ok {
		return nil, ErrUnknownAlgorithm
	}
	return entry.factory()
}

func AEADVersion(id string) (int, bool) {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	entry, ok := registry.aead[id]
	return entry.version, ok
}

func KDFVersion(id string) (int, bool) {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	entry, ok := registry.kdf[id]
	return entry.version, ok
}

func KEMVersion(id string) (int, bool) {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	entry, ok := registry.kem[id]
	return entry.version, ok
}

func SetDefaultAEAD(id string) error {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if _, ok := registry.aead[id]; !ok {
		return ErrUnknownAlgorithm
	}
	registry.defA = id
	return nil
}

func SetDefaultKDF(id string) error {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if _, ok := registry.kdf[id]; !ok {
		return ErrUnknownAlgorithm
	}
	registry.defK = id
	return nil
}

func DefaultAEAD() (AEAD, error) {
	registry.mu.RLock()
	id := registry.defA
	registry.mu.RUnlock()
	if id == "" {
		return nil, ErrUnknownAlgorithm
	}
	return ResolveAEAD(id)
}

func DefaultKDF() (KDF, error) {
	registry.mu.RLock()
	id := registry.defK
	registry.mu.RUnlock()
	if id == "" {
		return nil, ErrUnknownAlgorithm
	}
	return ResolveKDF(id)
}

package crypto

import (
	"crypto/rand"
	"encoding/binary"
)

const (
	FormatVersion   = 3
	EnvelopeMagic   = "GTC1"
	headerSaltSize  = 16
	headerMaxString = 64
)

type Header struct {
	Version int
	AEAD    string
	KDF     string
	KEM     string
}

type Options struct {
	AllowDowngrade bool
}

func EncodeHeader(header Header) ([]byte, error) {
	if header.Version < 1 || header.Version > FormatVersion {
		return nil, ErrHeader
	}
	if header.AEAD == "" || header.KDF == "" {
		return nil, ErrHeader
	}
	if len(header.AEAD) > headerMaxString || len(header.KDF) > headerMaxString || len(header.KEM) > headerMaxString {
		return nil, ErrHeader
	}
	out := make([]byte, 0, 32+len(header.AEAD)+len(header.KDF)+len(header.KEM))
	out = append(out, EnvelopeMagic...)
	out = append(out, byte(header.Version))
	for _, name := range []string{header.AEAD, header.KDF, header.KEM} {
		var length [2]byte
		binary.LittleEndian.PutUint16(length[:], uint16(len(name)))
		out = append(out, length[:]...)
		out = append(out, name...)
	}
	return out, nil
}

func ParseHeader(data []byte) (Header, int, error) {
	var header Header
	if len(data) < len(EnvelopeMagic)+1+6 || string(data[:len(EnvelopeMagic)]) != EnvelopeMagic {
		return header, 0, ErrHeader
	}
	header.Version = int(data[len(EnvelopeMagic)])
	if header.Version < 1 || header.Version > FormatVersion {
		return header, 0, ErrHeader
	}
	offset := len(EnvelopeMagic) + 1
	names := make([]string, 3)
	for index := range names {
		if offset+2 > len(data) {
			return header, 0, ErrHeader
		}
		length := int(binary.LittleEndian.Uint16(data[offset : offset+2]))
		offset += 2
		if length > headerMaxString || offset+length > len(data) {
			return header, 0, ErrHeader
		}
		names[index] = string(data[offset : offset+length])
		offset += length
	}
	if names[0] == "" || names[1] == "" {
		return header, 0, ErrHeader
	}
	header.AEAD = names[0]
	header.KDF = names[1]
	header.KEM = names[2]
	if _, ok := AEADVersion(header.AEAD); !ok {
		return header, 0, ErrUnknownAlgorithm
	}
	if _, ok := KDFVersion(header.KDF); !ok {
		return header, 0, ErrUnknownAlgorithm
	}
	if header.KEM != "" {
		if _, ok := KEMVersion(header.KEM); !ok {
			return header, 0, ErrUnknownAlgorithm
		}
	}
	return header, offset, nil
}

func Seal(header Header, password, salt, plaintext, aad []byte, options Options) ([]byte, error) {
	if header.Version < FormatVersion && !options.AllowDowngrade {
		return nil, ErrDowngrade
	}
	head, err := EncodeHeader(header)
	if err != nil {
		return nil, err
	}
	aead, err := ResolveAEAD(header.AEAD)
	if err != nil {
		return nil, err
	}
	kdf, err := ResolveKDF(header.KDF)
	if err != nil {
		return nil, err
	}
	if len(salt) != headerSaltSize {
		return nil, ErrEnvelope
	}
	key, err := kdf.Derive(password, salt, nil, aead.KeySize())
	if err != nil {
		return nil, err
	}
	defer clear(key)
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	defer clear(nonce)
	sealed, err := aead.Seal(nil, nonce, key, plaintext, aad)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, len(head)+len(salt)+len(nonce)+len(sealed))
	out = append(out, head...)
	out = append(out, salt...)
	out = append(out, nonce...)
	out = append(out, sealed...)
	return out, nil
}

func Open(envelope, password, aad []byte) ([]byte, Header, error) {
	header, offset, err := ParseHeader(envelope)
	if err != nil {
		return nil, header, err
	}
	aead, err := ResolveAEAD(header.AEAD)
	if err != nil {
		return nil, header, err
	}
	kdf, err := ResolveKDF(header.KDF)
	if err != nil {
		return nil, header, err
	}
	nonceSize := aead.NonceSize()
	if offset+headerSaltSize+nonceSize+1 > len(envelope) {
		return nil, header, ErrEnvelope
	}
	salt := envelope[offset : offset+headerSaltSize]
	nonce := envelope[offset+headerSaltSize : offset+headerSaltSize+nonceSize]
	sealed := envelope[offset+headerSaltSize+nonceSize:]
	key, err := kdf.Derive(password, salt, nil, aead.KeySize())
	if err != nil {
		return nil, header, err
	}
	defer clear(key)
	plain, err := aead.Open(nil, nonce, key, sealed, aad)
	if err != nil {
		return nil, header, err
	}
	return plain, header, nil
}

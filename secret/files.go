package secret

import (
	"crypto/rand"
	"crypto/sha1"
	"encoding/binary"
	"github.com/i-execute/GTG/internal/mask"
	"io"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/tl"
)

const FileKeySize = 32

func GenerateFileKey(rng io.Reader) (key, iv []byte, err error) {
	if rng == nil {
		rng = rand.Reader
	}
	key = make([]byte, FileKeySize)
	iv = make([]byte, FileKeySize)
	if _, err := io.ReadFull(rng, key); err != nil {
		return nil, nil, err
	}
	if _, err := io.ReadFull(rng, iv); err != nil {
		clear(key)
		return nil, nil, err
	}
	return key, iv, nil
}

func FileFingerprint(key []byte) int32 {
	digest := sha1.Sum(key)
	return int32(binary.LittleEndian.Uint32(digest[12:16]))
}

func EncryptFile(key, iv, plaintext []byte, rng io.Reader) ([]byte, error) {
	if len(key) != FileKeySize || len(iv) != FileKeySize {
		return nil, ErrSecret
	}
	if rng == nil {
		rng = rand.Reader
	}
	padded := make([]byte, len(plaintext))
	copy(padded, plaintext)
	for len(padded)%16 != 0 {
		padded = append(padded, 0)
	}
	if len(padded) == 0 {
		padded = make([]byte, 16)
	}
	extra := make([]byte, 16)
	if _, err := io.ReadFull(rng, extra); err != nil {
		return nil, err
	}
	padded = append(padded, extra...)
	engine, err := core.NewIGE(key)
	if err != nil {
		return nil, err
	}
	defer engine.Destroy()
	out := make([]byte, len(padded))
	if err := engine.Encrypt(out, padded, iv); err != nil {
		return nil, err
	}
	clear(padded)
	return out, nil
}

func DecryptFile(key, iv, ciphertext []byte) ([]byte, error) {
	if len(key) != FileKeySize || len(iv) != FileKeySize || len(ciphertext) == 0 || len(ciphertext)%16 != 0 {
		return nil, ErrSecret
	}
	engine, err := core.NewIGE(key)
	if err != nil {
		return nil, err
	}
	defer engine.Destroy()
	out := make([]byte, len(ciphertext))
	if err := engine.Decrypt(out, ciphertext, iv); err != nil {
		return nil, err
	}
	return out, nil
}

func FileMedia(name, mimeType string, size int64, key, iv []byte, caption string) tl.Dynamic {
	return tl.Dynamic{
		Name: mask.DecryptedMessageMediaDocument.String(),
		Fields: map[string]any{
			"thumb":      []byte{},
			"thumb_w":    int32(0),
			"thumb_h":    int32(0),
			"mime_type":  mimeType,
			"size":       size,
			"key":        key,
			"iv":         iv,
			"attributes": []any{tl.Dynamic{Name: mask.DocumentAttributeFilename.String(), Fields: map[string]any{"file_name": name}}},
			"caption":    caption,
		},
	}
}

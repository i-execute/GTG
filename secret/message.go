package secret

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"github.com/i-execute/GTG/internal/mask"
	"io"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/crypto"
	"github.com/i-execute/GTG/tl"
)

var ErrSecret = errors.New("gtg: secret chat message rejected")

const (
	fingerprintSize = 8
	messageKeySize  = 16
	minPayloadPad   = 12
	maxPayloadPad   = 1024
)

func SealMessage(chat *core.SecretChat, direction core.SecretChatDirection, inner tl.Dynamic, rng io.Reader) ([]byte, error) {
	if chat == nil || inner.Name == "" {
		return nil, ErrSecret
	}
	if rng == nil {
		rng = rand.Reader
	}
	encoded, err := Schema().Encode(inner)
	if err != nil {
		return nil, err
	}
	payload := make([]byte, 4, 4+len(encoded)+maxPayloadPad)
	binary.LittleEndian.PutUint32(payload, uint32(len(encoded)))
	payload = append(payload, encoded...)
	clear(encoded)
	pad := minPayloadPad
	for (len(payload)+pad)%16 != 0 {
		pad++
	}
	if pad > maxPayloadPad {
		return nil, ErrSecret
	}
	grow := make([]byte, pad)
	if _, err := io.ReadFull(rng, grow); err != nil {
		return nil, err
	}
	payload = append(payload, grow...)
	clear(grow)
	buffer := make([]byte, 0, len(payload))
	messageKey, ciphertext, err := chat.Seal(buffer, payload, direction)
	if err != nil {
		return nil, err
	}
	clear(payload)
	fingerprint := chat.KeyFingerprint()
	out := make([]byte, 0, fingerprintSize+messageKeySize+len(ciphertext))
	out = append(out, fingerprint[:]...)
	out = append(out, messageKey[:]...)
	out = append(out, ciphertext...)
	return out, nil
}

func OpenMessage(chat *core.SecretChat, direction core.SecretChatDirection, data []byte) (tl.Dynamic, error) {
	if chat == nil || len(data) < fingerprintSize+messageKeySize+16 {
		return tl.Dynamic{}, ErrSecret
	}
	fingerprint := chat.KeyFingerprint()
	if !core.DHFingerprintMatches(fingerprint, keyFingerprintBytes(data[:fingerprintSize])) {
		return tl.Dynamic{}, fmt.Errorf("%w: key fingerprint", ErrSecret)
	}
	messageKey := make([]byte, messageKeySize)
	copy(messageKey, data[fingerprintSize:fingerprintSize+messageKeySize])
	ciphertext := data[fingerprintSize+messageKeySize:]
	buffer := make([]byte, 0, len(ciphertext))
	payload, err := chat.Open(buffer, messageKey, ciphertext, direction)
	if err != nil {
		return tl.Dynamic{}, err
	}
	defer clear(payload)
	if len(payload) < 4 {
		return tl.Dynamic{}, ErrSecret
	}
	size := int(binary.LittleEndian.Uint32(payload))
	if size <= 0 || size > len(payload)-4 {
		return tl.Dynamic{}, ErrSecret
	}
	decoded, _, err := Schema().DecodeWithLimits(payload[4:4+size], tl.Limits{})
	if err != nil {
		return tl.Dynamic{}, err
	}
	return decoded, nil
}

func keyFingerprintBytes(data []byte) [8]byte {
	var out [8]byte
	copy(out[:], data[:fingerprintSize])
	return out
}

func WrapLayer(inner tl.Dynamic, inSeq, outSeq int32, rng io.Reader) (tl.Dynamic, error) {
	if rng == nil {
		rng = rand.Reader
	}
	random := make([]byte, 15)
	if _, err := io.ReadFull(rng, random); err != nil {
		return tl.Dynamic{}, err
	}
	return tl.Dynamic{
		Name: mask.DecryptedMessageLayer.String(),
		Fields: map[string]any{
			"random_bytes": random,
			"layer":        int32(SecretLayer),
			"in_seq_no":    inSeq,
			"out_seq_no":   outSeq,
			"message":      inner,
		},
	}, nil
}

func UnwrapLayer(outer tl.Dynamic) (tl.Dynamic, int32, int32, error) {
	if outer.Name != mask.DecryptedMessageLayer.String() && outer.Name != mask.DecryptedMessageLayer8.String() {
		message, ok := outer.Fields["message"].(tl.Dynamic)
		if !ok {
			return tl.Dynamic{}, 0, 0, ErrSecret
		}
		return message, 0, 0, nil
	}
	message, ok := outer.Fields["message"].(tl.Dynamic)
	if !ok {
		return tl.Dynamic{}, 0, 0, ErrSecret
	}
	return message, fieldInt32(outer, "in_seq_no"), fieldInt32(outer, "out_seq_no"), nil
}

func fieldInt32(value tl.Dynamic, name string) int32 {
	switch raw := value.Fields[name].(type) {
	case int32:
		return raw
	case int:
		return int32(raw)
	case int64:
		return int32(raw)
	}
	return 0
}

func fieldInt64(value tl.Dynamic, name string) int64 {
	switch raw := value.Fields[name].(type) {
	case int64:
		return raw
	case int32:
		return int64(raw)
	case int:
		return int64(raw)
	}
	return 0
}

func fieldString(value tl.Dynamic, name string) string {
	raw, _ := value.Fields[name].(string)
	return raw
}

func fieldBytes(value tl.Dynamic, name string) []byte {
	raw, _ := value.Fields[name].([]byte)
	return raw
}

type secretChatAEAD struct{}

func (secretChatAEAD) ID() string     { return "gtg-secret-chat-mtproto2" }
func (secretChatAEAD) Version() int   { return 1 }
func (secretChatAEAD) KeySize() int   { return core.DHKeySize }
func (secretChatAEAD) NonceSize() int { return 1 }
func (secretChatAEAD) Seal(dst, nonce, key, plaintext, aad []byte) ([]byte, error) {
	direction, err := directionFromNonce(nonce)
	if err != nil {
		return nil, err
	}
	chat, err := core.NewSecretChat(key)
	if err != nil {
		return nil, err
	}
	defer chat.Destroy()
	pad := 16 - len(plaintext)%16
	padded := make([]byte, len(plaintext)+pad)
	copy(padded, plaintext)
	for index := len(plaintext); index < len(padded); index++ {
		padded[index] = byte(pad)
	}
	defer clear(padded)
	buffer := dst
	if cap(buffer)-len(buffer) < len(padded) {
		buffer = make([]byte, len(dst), len(dst)+len(padded))
		copy(buffer, dst)
	}
	messageKey, ciphertext, err := chat.Seal(buffer, padded, direction)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, messageKeySize+len(ciphertext))
	out = append(out, messageKey[:]...)
	out = append(out, ciphertext...)
	return out, nil
}

func (secretChatAEAD) Open(dst, nonce, key, ciphertext, aad []byte) ([]byte, error) {
	direction, err := directionFromNonce(nonce)
	if err != nil {
		return nil, err
	}
	if len(ciphertext) < messageKeySize+16 {
		return nil, ErrSecret
	}
	chat, err := core.NewSecretChat(key)
	if err != nil {
		return nil, err
	}
	defer chat.Destroy()
	var messageKey [messageKeySize]byte
	copy(messageKey[:], ciphertext[:messageKeySize])
	buffer := dst
	inner := ciphertext[messageKeySize:]
	if cap(buffer)-len(buffer) < len(inner) {
		buffer = make([]byte, len(dst), len(dst)+len(inner))
		copy(buffer, dst)
	}
	opened, err := chat.Open(buffer, messageKey[:], inner, direction)
	if err != nil {
		return nil, err
	}
	if len(opened) == 0 {
		return nil, ErrSecret
	}
	pad := int(opened[len(opened)-1])
	if pad < 1 || pad > 16 || pad > len(opened) {
		return nil, ErrSecret
	}
	return opened[:len(opened)-pad], nil
}

func directionFromNonce(nonce []byte) (core.SecretChatDirection, error) {
	if len(nonce) != 1 {
		return 0, ErrSecret
	}
	switch nonce[0] {
	case 0:
		return core.SecretChatFromOriginator, nil
	case 8:
		return core.SecretChatToOriginator, nil
	}
	return 0, ErrSecret
}

func init() {
	_ = crypto.RegisterAEAD("gtg-secret-chat-mtproto2", 1, func() (crypto.AEAD, error) {
		return secretChatAEAD{}, nil
	})
}

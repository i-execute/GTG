package crypto

import (
	"crypto/ecdh"
	"crypto/rand"
	"crypto/sha256"
	"errors"

	"github.com/cloudflare/circl/kem/mlkem/mlkem768"
)

var ErrKEM = errors.New("gtg crypto: kem operation failed")

type KeyGenerator interface {
	GenerateKeyPair() (public, private []byte, err error)
}

type mlkemKEM struct{}

func (mlkemKEM) ID() string   { return "ml-kem-768" }
func (mlkemKEM) Version() int { return 1 }

func (mlkemKEM) PublicKeySize() int    { return mlkem768.Scheme().PublicKeySize() }
func (mlkemKEM) PrivateKeySize() int   { return mlkem768.Scheme().PrivateKeySize() }
func (mlkemKEM) CiphertextSize() int   { return mlkem768.Scheme().CiphertextSize() }
func (mlkemKEM) SharedSecretSize() int { return mlkem768.Scheme().SharedKeySize() }

func (mlkemKEM) GenerateKeyPair() ([]byte, []byte, error) {
	public, private, err := mlkem768.Scheme().GenerateKeyPair()
	if err != nil {
		return nil, nil, err
	}
	publicBytes, err := public.MarshalBinary()
	if err != nil {
		return nil, nil, err
	}
	privateBytes, err := private.MarshalBinary()
	if err != nil {
		return nil, nil, err
	}
	return publicBytes, privateBytes, nil
}

func (m mlkemKEM) Encapsulate(publicKey []byte) ([]byte, []byte, error) {
	key, err := mlkem768.Scheme().UnmarshalBinaryPublicKey(publicKey)
	if err != nil {
		return nil, nil, err
	}
	ciphertext, shared, err := mlkem768.Scheme().Encapsulate(key)
	if err != nil {
		return nil, nil, err
	}
	return ciphertext, shared, nil
}

func (m mlkemKEM) Decapsulate(privateKey, ciphertext []byte) ([]byte, error) {
	key, err := mlkem768.Scheme().UnmarshalBinaryPrivateKey(privateKey)
	if err != nil {
		return nil, err
	}
	return mlkem768.Scheme().Decapsulate(key, ciphertext)
}

type x25519KEM struct{}

func (x25519KEM) ID() string            { return "x25519" }
func (x25519KEM) Version() int          { return 1 }
func (x25519KEM) PublicKeySize() int    { return 32 }
func (x25519KEM) PrivateKeySize() int   { return 32 }
func (x25519KEM) CiphertextSize() int   { return 32 }
func (x25519KEM) SharedSecretSize() int { return 32 }

func (x25519KEM) GenerateKeyPair() ([]byte, []byte, error) {
	private, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	return private.PublicKey().Bytes(), private.Bytes(), nil
}

func (x25519KEM) Encapsulate(publicKey []byte) ([]byte, []byte, error) {
	peer, err := ecdh.X25519().NewPublicKey(publicKey)
	if err != nil {
		return nil, nil, err
	}
	ephemeral, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	shared, err := ephemeral.ECDH(peer)
	if err != nil {
		return nil, nil, err
	}
	return ephemeral.PublicKey().Bytes(), shared, nil
}

func (x25519KEM) Decapsulate(privateKey, ciphertext []byte) ([]byte, error) {
	self, err := ecdh.X25519().NewPrivateKey(privateKey)
	if err != nil {
		return nil, err
	}
	peer, err := ecdh.X25519().NewPublicKey(ciphertext)
	if err != nil {
		return nil, err
	}
	return self.ECDH(peer)
}

type hybridKEM struct {
	id   string
	head KEM
	tail KEM
}

func NewHybridKEM(id string, head, tail KEM) KEM {
	return &hybridKEM{id: id, head: head, tail: tail}
}

func (h *hybridKEM) ID() string   { return h.id }
func (h *hybridKEM) Version() int { return 1 }

func (h *hybridKEM) PublicKeySize() int    { return h.head.PublicKeySize() + h.tail.PublicKeySize() }
func (h *hybridKEM) PrivateKeySize() int   { return h.head.PrivateKeySize() + h.tail.PrivateKeySize() }
func (h *hybridKEM) CiphertextSize() int   { return h.head.CiphertextSize() + h.tail.CiphertextSize() }
func (h *hybridKEM) SharedSecretSize() int { return sha256.Size }

func (h *hybridKEM) GenerateKeyPair() ([]byte, []byte, error) {
	headPublic, headPrivate, err := h.head.(KeyGenerator).GenerateKeyPair()
	if err != nil {
		return nil, nil, err
	}
	tailPublic, tailPrivate, err := h.tail.(KeyGenerator).GenerateKeyPair()
	if err != nil {
		return nil, nil, err
	}
	return append(append([]byte(nil), headPublic...), tailPublic...), append(append([]byte(nil), headPrivate...), tailPrivate...), nil
}

func (h *hybridKEM) combine(headSecret, tailSecret []byte) []byte {
	digest := sha256.New()
	digest.Write([]byte("gtg/hybrid-kem/v1"))
	digest.Write(headSecret)
	digest.Write(tailSecret)
	return digest.Sum(nil)
}

func (h *hybridKEM) Encapsulate(publicKey []byte) ([]byte, []byte, error) {
	if len(publicKey) != h.PublicKeySize() {
		return nil, nil, ErrKEM
	}
	split := h.head.PublicKeySize()
	headCiphertext, headSecret, err := h.head.Encapsulate(publicKey[:split])
	if err != nil {
		return nil, nil, err
	}
	tailCiphertext, tailSecret, err := h.tail.Encapsulate(publicKey[split:])
	if err != nil {
		return nil, nil, err
	}
	ciphertext := append(append([]byte(nil), headCiphertext...), tailCiphertext...)
	shared := h.combine(headSecret, tailSecret)
	return ciphertext, shared, nil
}

func (h *hybridKEM) Decapsulate(privateKey, ciphertext []byte) ([]byte, error) {
	if len(privateKey) != h.PrivateKeySize() || len(ciphertext) != h.CiphertextSize() {
		return nil, ErrKEM
	}
	privateSplit := h.head.PrivateKeySize()
	cipherSplit := h.head.CiphertextSize()
	headSecret, err := h.head.Decapsulate(privateKey[:privateSplit], ciphertext[:cipherSplit])
	if err != nil {
		return nil, err
	}
	tailSecret, err := h.tail.Decapsulate(privateKey[privateSplit:], ciphertext[cipherSplit:])
	if err != nil {
		return nil, err
	}
	return h.combine(headSecret, tailSecret), nil
}

func init() {
	_ = RegisterKEM("ml-kem-768", 1, func() (KEM, error) { return mlkemKEM{}, nil })
	_ = RegisterKEM("x25519", 1, func() (KEM, error) { return x25519KEM{}, nil })
	_ = RegisterKEM("hybrid-mlkem768-x25519", 1, func() (KEM, error) {
		head, err := ResolveKEM("ml-kem-768")
		if err != nil {
			return nil, err
		}
		tail, err := ResolveKEM("x25519")
		if err != nil {
			return nil, err
		}
		return NewHybridKEM("hybrid-mlkem768-x25519", head, tail), nil
	})
}

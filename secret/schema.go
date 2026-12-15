package secret

import (
	"bytes"
	"compress/flate"
	_ "embed"
	"encoding/binary"
	"fmt"
	"io"
	"sync"

	"github.com/i-execute/GTG/internal/tlparse"
	"github.com/i-execute/GTG/tl"
)

//go:embed decrypted_bundle.dat
var decryptedBundle []byte

var (
	schemaOnce sync.Once
	schemaObj  *tl.Schema
	schemaErr  error
)

const SecretLayer = 143

func Schema() *tl.Schema {
	schemaOnce.Do(func() {
		raw, err := unpackBundle(decryptedBundle)
		if err != nil {
			schemaErr = err
			return
		}
		extra, err := tlparse.ParseString(string(raw))
		if err != nil {
			schemaErr = err
			return
		}
		schemaObj, schemaErr = tl.Build(extra)
	})
	if schemaErr != nil {
		panic(schemaErr)
	}
	return schemaObj
}

func unpackBundle(bundle []byte) ([]byte, error) {
	if len(bundle) <= 16 {
		return nil, fmt.Errorf("%w: truncated secret schema bundle", ErrSecret)
	}
	masked := make([]byte, len(bundle)-16)
	copy(masked, bundle[16:])
	xorSecretStream(masked, bundle[:16])
	reader := flate.NewReader(bytes.NewReader(masked))
	raw, err := io.ReadAll(reader)
	reader.Close()
	clear(masked)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

func xorSecretStream(data, nonce []byte) {
	s0 := binary.LittleEndian.Uint64(nonce[0:8]) ^ 0x9e3779b97f4a7c15
	s1 := binary.LittleEndian.Uint64(nonce[8:16]) ^ 0xbf58476d1ce4e5b9
	i := 0
	for i < len(data) {
		s0 += 0x9e3779b97f4a7c15
		z := s0 ^ s1
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		z ^= z >> 31
		s1 = (s1 << 17) | (s1 >> 47)
		s1 ^= z
		for b := 0; b < 8 && i < len(data); b++ {
			data[i] ^= byte(z >> (8 * b))
			i++
		}
	}
}

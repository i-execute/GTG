//go:build ignore

package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
)

func xorStream(data, nonce []byte) {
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

func main() {
	raw, err := os.ReadFile("decrypted.tl")
	if err != nil {
		panic(err)
	}
	var compressed bytes.Buffer
	zw, err := flate.NewWriter(&compressed, flate.BestCompression)
	if err != nil {
		panic(err)
	}
	if _, err := zw.Write(raw); err != nil {
		panic(err)
	}
	if err := zw.Close(); err != nil {
		panic(err)
	}
	payload := compressed.Bytes()
	digest := sha256.Sum256(payload)
	out := make([]byte, 16+len(payload))
	copy(out[:16], digest[:16])
	copy(out[16:], payload)
	xorStream(out[16:], out[:16])
	if err := os.WriteFile("decrypted_bundle.dat", out, 0o644); err != nil {
		panic(err)
	}
	fmt.Printf("secret/pack_gen: %d bytes raw -> %d bytes packed\n", len(raw), len(out))
}

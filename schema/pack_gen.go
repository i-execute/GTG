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

func main() {
	api, err := os.ReadFile("builtin_api.tl")
	if err != nil {
		fatalf("read builtin_api.tl: %v", err)
	}
	mt, err := os.ReadFile("builtin_mtproto.tl")
	if err != nil {
		fatalf("read builtin_mtproto.tl: %v", err)
	}
	wire, err := os.ReadFile("builtin_wire.tl")
	if err != nil {
		fatalf("read builtin_wire.tl: %v", err)
	}

	raw := make([]byte, 0, 12+len(api)+len(mt)+len(wire))
	raw = binary.LittleEndian.AppendUint32(raw, uint32(len(api)))
	raw = append(raw, api...)
	raw = binary.LittleEndian.AppendUint32(raw, uint32(len(mt)))
	raw = append(raw, mt...)
	raw = binary.LittleEndian.AppendUint32(raw, uint32(len(wire)))
	raw = append(raw, wire...)

	var compressed bytes.Buffer
	zw, err := flate.NewWriter(&compressed, flate.BestCompression)
	if err != nil {
		fatalf("flate writer: %v", err)
	}
	if _, err := zw.Write(raw); err != nil {
		fatalf("flate write: %v", err)
	}
	if err := zw.Close(); err != nil {
		fatalf("flate close: %v", err)
	}
	payload := compressed.Bytes()

	// Deterministic 16-byte nonce from the compressed payload for reproducible builds.
	digest := sha256.Sum256(payload)
	out := make([]byte, 16+len(payload))
	copy(out[:16], digest[:16])
	copy(out[16:], payload)
	xorStream(out[16:], out[:16])

	if err := os.WriteFile("builtin_bundle.dat", out, 0o644); err != nil {
		fatalf("write builtin_bundle.dat: %v", err)
	}
	fmt.Printf("schema/pack_gen: %d bytes raw -> %d bytes packed (builtin_bundle.dat)\n", len(raw), len(out))
}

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

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "pack_gen: "+format+"\n", args...)
	os.Exit(1)
}

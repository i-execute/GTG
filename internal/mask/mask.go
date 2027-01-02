package mask

import (
	"encoding/binary"
	"sync"
)

type S struct {
	data []byte
	once sync.Once
	out  string
}

func (s *S) String() string {
	s.once.Do(func() {
		if len(s.data) <= 16 {
			return
		}
		buf := make([]byte, len(s.data)-16)
		copy(buf, s.data[16:])
		xorStream(buf, s.data[:16])
		s.out = string(buf)
		clear(buf)
	})
	return s.out
}

func Seal(plain string, nonce []byte) []byte {
	out := make([]byte, 16+len(plain))
	copy(out[:16], nonce)
	copy(out[16:], plain)
	xorStream(out[16:], out[:16])
	return out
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

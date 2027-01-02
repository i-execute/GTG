package core

import "encoding/binary"

type sha256State struct {
	h      [8]uint32
	x      [64]byte
	nx     int
	length uint64
}

var sha256StateUseNative = true
var nativeSHA256Blocks func(*[8]uint32, []byte)

var (
	sha256Table   [64]uint32
	sha256NITable [128]uint32
	sha256IV      [8]uint32
)

var sha256TableMasked = [64]uint32{
	0xdcbd5621, 0x6aebf743, 0x202016a0, 0xe641fd5d, 0xb0ce924e, 0x5a5c9c5f, 0x2f8e459f, 0x9c59af81,
	0x696e8079, 0x39fe3f7b, 0x81331429, 0x0a1ab6e3, 0xab8459c9, 0xd2108f28, 0x570e6ec4, 0x877c5488,
	0x2410b6c8, 0x95214f24, 0xfb62dff9, 0x4abbdd84, 0xc5b5858a, 0x281467d4, 0x40c4b557, 0xe0e1defe,
	0x8813d2e3, 0x22007ba7, 0xb7c6d0af, 0x3eb05f37, 0xfd1d51fe, 0x602506e1, 0x295ca262, 0xbd93d22b,
	0x04f93e5c, 0xf3494f4a, 0x1a4bf673, 0x8233d80b, 0x2e157de1, 0xb3493275, 0xfef5bb75, 0x6aae8371,
	0xd05f31a0, 0x44ee74d1, 0xa4d3c747, 0x27c1d7e3, 0x4b235bc4, 0xc2dceb52, 0x7a671306, 0x1817f06c,
	0x9ba64cbf, 0x2221abca, 0x91728613, 0x077e965d, 0x94ce68b6, 0x693f3bd4, 0xfa170164, 0x33b16ab7,
	0xa12cbc3f, 0x37120b05, 0x4d94dd93, 0xcfa7dd18, 0x6dcaf757, 0xd3482e2d, 0x4fd5dfa4, 0xad40d11e,
}

var sha256IVMasked = [8]uint32{
	0x8ecc051e, 0x258eb217, 0x2493a55d, 0x37cd7682, 0x5d98efaa, 0x1dbf9fe2, 0x1fcdf950, 0xe1b2970d,
}

func init() {
	for i := 0; i < 64; i++ {
		mask := uint32(0x9e3779b9) ^ (uint32(i) * 0x85ebca6b)
		w := sha256TableMasked[i] ^ mask
		sha256Table[i] = w
		group := i >> 2
		lane := i & 3
		sha256NITable[group*8+lane] = w
		sha256NITable[group*8+4+lane] = w
	}
	for i := 0; i < 8; i++ {
		mask := uint32(0x9e3779b9) ^ (uint32(i+64) * 0x85ebca6b)
		sha256IV[i] = sha256IVMasked[i] ^ mask
	}
}

func (s *sha256State) reset() {
	s.h = sha256InitialState()
	s.nx = 0
	s.length = 0
	clear(s.x[:])
}

func (s *sha256State) write(p []byte) {
	s.length += uint64(len(p))
	if s.nx != 0 {
		n := copy(s.x[s.nx:], p)
		s.nx += n
		p = p[n:]
		if s.nx == len(s.x) {
			s.block(s.x[:])
			s.nx = 0
		}
	}
	if len(p) >= 64 {
		full := len(p) &^ 63
		if sha256StateUseNative && nativeSHA256Blocks != nil {
			nativeSHA256Blocks(&s.h, p[:full])
		} else {
			for i := 0; i < full; i += 64 {
				s.block(p[i : i+64])
			}
		}
		p = p[full:]
	}
	if len(p) != 0 {
		s.nx = copy(s.x[:], p)
	}
}

func (s *sha256State) finish() {
	bits := s.length << 3
	s.x[s.nx] = 0x80
	s.nx++
	if s.nx > 56 {
		clear(s.x[s.nx:])
		s.block(s.x[:])
		s.nx = 0
	}
	clear(s.x[s.nx:56])
	binary.BigEndian.PutUint64(s.x[56:], bits)
	s.block(s.x[:])
	clear(s.x[:])
}

func (s *sha256State) sum(out *[32]byte) {
	s.finish()
	sha256StateBytes(out, &s.h)
}

func (s *sha256State) sumMessageKey(out *[16]byte) {
	s.finish()
	for i, word := range s.h[2:6] {
		binary.BigEndian.PutUint32(out[i*4:], word)
	}
}

func (s *sha256State) block(p []byte) {
	if sha256StateUseNative && nativeSHA256Block != nil {
		for len(p) >= 64 {
			nativeSHA256Block(&s.h, (*[64]byte)(p[:64]))
			p = p[64:]
		}
		return
	}
	var w [64]uint32
	for i := 0; i < 16; i++ {
		w[i] = uint32(p[i*4])<<24 | uint32(p[i*4+1])<<16 | uint32(p[i*4+2])<<8 | uint32(p[i*4+3])
	}
	for i := 16; i < len(w); i++ {
		a := w[i-15]
		b := w[i-2]
		s0 := (a>>7 | a<<25) ^ (a>>18 | a<<14) ^ (a >> 3)
		s1 := (b>>17 | b<<15) ^ (b>>19 | b<<13) ^ (b >> 10)
		w[i] = w[i-16] + s0 + w[i-7] + s1
	}
	a, b, c, d := s.h[0], s.h[1], s.h[2], s.h[3]
	e, f, g, h := s.h[4], s.h[5], s.h[6], s.h[7]
	for i := range w {
		s1 := (e>>6 | e<<26) ^ (e>>11 | e<<21) ^ (e>>25 | e<<7)
		ch := g ^ (e & (f ^ g))
		t1 := h + s1 + ch + sha256Table[i] + w[i]
		s0 := (a>>2 | a<<30) ^ (a>>13 | a<<19) ^ (a>>22 | a<<10)
		maj := (a & b) | (c & (a | b))
		t2 := s0 + maj
		h, g, f, e, d, c, b, a = g, f, e, d+t1, c, b, a, t1+t2
	}
	s.h[0] += a
	s.h[1] += b
	s.h[2] += c
	s.h[3] += d
	s.h[4] += e
	s.h[5] += f
	s.h[6] += g
	s.h[7] += h
	clear(w[:])
}

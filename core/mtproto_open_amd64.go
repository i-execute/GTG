package core

func init() {
	nativeMTProtoOpenFused = decryptIGEHashFused
}

func decryptIGEHashFused(dst, src []byte, dec *[240]byte, iv *[32]byte, state *[8]uint32, first *[64]byte, hashes uintptr)

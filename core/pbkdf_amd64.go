package core

import "os"

func init() {
	if os.Getenv("GTG_KERNEL") != "purego" && hasSHA256NI() {
		nativeSHA256Block = sha256BlockNI
		nativeSHA256Blocks = sha256BlocksNI
		nativePBKDF2Iterations = pbkdf2NIIterations
		nativeDerivePair = derivePairAsm
	}
}

func hasSHA256NI() bool
func sha256BlockNI(state *[8]uint32, block *[64]byte)
func sha256BlocksNI(state *[8]uint32, data []byte)

func derivePairAsm(blocks *[128]byte, state *[8]uint32, key, iv *[32]byte)

func pbkdf2NIIterations(state, inner, outer *[8]uint32, u, out *[32]byte, iterations int)

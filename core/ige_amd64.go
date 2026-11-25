package core

import "os"

func init() {
	if !hasAESNI() {
		return
	}
	configureAESNIKernel(os.Getenv("GTG_KERNEL"))
}

func configureAESNIKernel(requested string) {
	nativeIGEPrepare = nil
	nativeIGEEncrypt = nil
	nativeIGEDecrypt = nil
	nativeIGEEncrypt4 = nil
	nativeIGEReferenceEncrypt = nil
	nativeIGEReferenceDecrypt = nil
	nativeIGEEncrypt4Varied = nil
	nativeIGEDecrypt4Varied = nil
	if requested == "purego" {
		selectedIGEKernel = "purego"
		return
	}
	nativeIGEPrepare = expand256AESNI
	nativeIGEEncrypt4 = encryptIGE4AESNI
	nativeIGEReferenceEncrypt = referenceIGEEncryptAESNI
	nativeIGEReferenceDecrypt = referenceIGEDecryptAESNI
	if requested == "aesni-reference" {
		nativeIGEEncrypt = encryptIGEAESNI
		nativeIGEDecrypt = decryptIGEAESNI
		selectedIGEKernel = "aesni-reference"
		return
	}
	nativeIGEEncrypt = encryptIGEFoldAESNI
	nativeIGEDecrypt = decryptIGEFoldAESNI
	nativeIGEEncrypt4Varied = encryptIGE4VariedAESNI
	nativeIGEDecrypt4Varied = decryptIGE4VariedAESNI
	if requested == "aesni-folded" {
		selectedIGEKernel = "aesni-folded"
		return
	}
	selectedIGEKernel = "aesni-folded"
}

func hasAESNI() bool
func expand256AESNI(key *[32]byte, enc, dec *[240]byte)
func encryptIGEAESNI(dst, src []byte, enc *[240]byte, iv *[32]byte)
func encryptIGEFoldAESNI(dst, src []byte, enc *[240]byte, iv *[32]byte)
func decryptIGEAESNI(dst, src []byte, dec *[240]byte, iv *[32]byte)
func decryptIGEFoldAESNI(dst, src []byte, dec *[240]byte, iv *[32]byte)
func referenceIGEEncryptAESNI(dst, src []byte, enc *[240]byte)
func referenceIGEDecryptAESNI(dst, src []byte, dec *[240]byte)
func encryptIGE4VariedAESNI(streams *IGEKeyStream, blocks uintptr)
func decryptIGE4VariedAESNI(streams *IGEKeyStream, blocks uintptr)
func encryptIGE4AESNI(streams *IGEStream, enc *[240]byte, blocks uintptr)

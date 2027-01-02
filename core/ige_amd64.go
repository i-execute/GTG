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
	nativeIGEPrepareEnc = nil
	nativeIGEEncrypt = nil
	nativeIGEDecrypt = nil
	nativeIGEEncrypt4 = nil
	nativeIGEReferenceEncrypt = nil
	nativeIGEReferenceDecrypt = nil
	nativeIGEEncrypt2Varied = nil
	nativeIGEDecrypt2Varied = nil
	nativeIGEEncrypt4Varied = nil
	nativeIGEDecrypt4Varied = nil
	if requested == "purego" {
		selectedIGEKernel = "purego"
		return
	}
	nativeIGEPrepare = expand256AESNI
	nativeIGEPrepareEnc = expand256EncAESNI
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
	if requested == "vaes2" && hasVAES2() {
		nativeIGEEncrypt2Varied = encryptIGE2VariedVAES
		nativeIGEDecrypt2Varied = decryptIGE2VariedVAES
		selectedIGEKernel = "vaes2"
		return
	}
	if requested == "vaes4" && hasVAES4() {
		nativeIGEEncrypt2Varied = encryptIGE2VariedVAES
		nativeIGEDecrypt2Varied = decryptIGE2VariedVAES
		nativeIGEEncrypt4Varied = encryptIGE4VariedVAES
		nativeIGEDecrypt4Varied = decryptIGE4VariedVAES
		selectedIGEKernel = "vaes4"
		return
	}
	nativeIGEEncrypt4Varied = encryptIGE4VariedAESNI
	nativeIGEDecrypt4Varied = decryptIGE4VariedAESNI
	selectedIGEKernel = "aesni-folded"
}

func hasAESNI() bool
func hasVAES2() bool
func hasVAES4() bool
func expand256AESNI(key *[32]byte, enc, dec *[240]byte)
func expand256EncAESNI(key *[32]byte, enc *[240]byte)
func encryptIGEAESNI(dst, src []byte, enc *[240]byte, iv *[32]byte)
func encryptIGEFoldAESNI(dst, src []byte, enc *[240]byte, iv *[32]byte)
func decryptIGEAESNI(dst, src []byte, dec *[240]byte, iv *[32]byte)
func decryptIGEFoldAESNI(dst, src []byte, dec *[240]byte, iv *[32]byte)
func referenceIGEEncryptAESNI(dst, src []byte, enc *[240]byte)
func referenceIGEDecryptAESNI(dst, src []byte, dec *[240]byte)
func encryptIGE2VariedVAES(streams *IGEKeyStream, blocks uintptr)
func decryptIGE2VariedVAES(streams *IGEKeyStream, blocks uintptr)
func encryptIGE4VariedAESNI(streams *IGEKeyStream, blocks uintptr)
func decryptIGE4VariedAESNI(streams *IGEKeyStream, blocks uintptr)
func encryptIGE4VariedVAES(streams *IGEKeyStream, blocks uintptr)
func decryptIGE4VariedVAES(streams *IGEKeyStream, blocks uintptr)
func encryptIGE4AESNI(streams *IGEStream, enc *[240]byte, blocks uintptr)

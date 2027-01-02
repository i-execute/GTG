#include "textflag.h"

TEXT ·decryptIGEHashFused(SB), NOSPLIT, $0-88
	MOVQ dst_base+0(FP), R13
	MOVQ src_base+24(FP), BX
	MOVQ src_len+32(FP), R8
	SHRQ $4, R8
	MOVQ dec+48(FP), CX
	MOVQ iv+56(FP), SI
	MOVQ state+64(FP), DI
	MOVQ first+72(FP), R12
	MOVQ hashes+80(FP), R11
	MOVOU 0(SI), X11
	MOVOU 16(SI), X12
	XORQ R9, R9
	MOVQ $2, R10
mtproto_fused_loop:
	MOVOU (BX), X4
	MOVOU X4, X0
	// Fold ciphertext whitening into independent key work on either side
	// of the AES chain. Only the previous plaintext feeds the first round.
	MOVOU 0(CX), X3
	PXOR X3, X0
	PXOR X12, X0
	MOVOU 16(CX), X3
	AESDEC X3, X0
	MOVOU 32(CX), X3
	AESDEC X3, X0
	MOVOU 48(CX), X3
	AESDEC X3, X0
	MOVOU 64(CX), X3
	AESDEC X3, X0
	MOVOU 80(CX), X3
	AESDEC X3, X0
	MOVOU 96(CX), X3
	AESDEC X3, X0
	MOVOU 112(CX), X3
	AESDEC X3, X0
	MOVOU 128(CX), X3
	AESDEC X3, X0
	MOVOU 144(CX), X3
	AESDEC X3, X0
	MOVOU 160(CX), X3
	AESDEC X3, X0
	MOVOU 176(CX), X3
	AESDEC X3, X0
	MOVOU 192(CX), X3
	AESDEC X3, X0
	MOVOU 208(CX), X3
	AESDEC X3, X0
	MOVOU 224(CX), X3
	PXOR X11, X3
	AESDECLAST X3, X0
	MOVOU X0, (R13)
	CMPQ R9, $2
	JAE mtproto_fused_no_first
	MOVQ R9, SI
	SHLQ $4, SI
	ADDQ $32, SI
	ADDQ R12, SI
	MOVOU X0, (SI)
mtproto_fused_no_first:
	MOVOU X4, X11
	MOVOU X0, X12
	ADDQ $16, R13
	ADDQ $16, BX
	INCQ R9
	DECQ R8
	CMPQ R9, R10
	JNE mtproto_fused_continue
	TESTQ R11, R11
	JE mtproto_fused_continue
	CMPQ R9, $2
	JNE mtproto_fused_hash_dst
	MOVQ R12, SI
	JMP mtproto_fused_hash_call
mtproto_fused_hash_dst:
	LEAQ -64(R13), SI
mtproto_fused_hash_call:
	LEAQ 64(SI), DX
	CALL ·sha256CompressNIRegs(SB)
	ADDQ $4, R10
	DECQ R11
mtproto_fused_continue:
	TESTQ R8, R8
	JNZ mtproto_fused_loop
	PXOR X0, X0
	PXOR X1, X1
	PXOR X2, X2
	PXOR X3, X3
	PXOR X4, X4
	PXOR X5, X5
	PXOR X6, X6
	PXOR X7, X7
	PXOR X8, X8
	PXOR X9, X9
	PXOR X10, X10
	PXOR X11, X11
	PXOR X12, X12
	PXOR X13, X13
	PXOR X14, X14
	PXOR X15, X15
	RET

//go:build windows && amd64

#include "textflag.h"

// batchReplay(calls *BatchCall, n uintptr) runs a batch (CallBatch). It is
// called as a C function through syscall.SyscallN, so it follows the
// Microsoft x64 calling convention: CX holds calls, DX holds n.
//
// calls points at n records of ten words, {fn, a1..a8, fixed}; fixed is
// not read, since the Microsoft x64 convention passes variadic integer arguments like fixed
// ones. Each fn is
// called with a1-a4 in CX, DX, R8, R9 and a5-a8 on the stack above the
// 32-byte shadow area the convention reserves for the callee; a function
// taking fewer arguments ignores the rest. R12 and R13 are callee-saved, so
// they survive each call; batchReplay saves and restores them, and BP, for
// its own caller.
//
// Stack alignment: SP is 8 mod 16 on entry (the return address); after the
// three pushes and the 64 bytes of shadow and argument area it is 0 mod 16
// at each CALL, as the convention requires.
TEXT batchReplay<>(SB), NOSPLIT|NOFRAME, $0
	PUSHQ BP
	MOVQ  SP, BP
	PUSHQ R12
	PUSHQ R13
	SUBQ  $64, SP

	MOVQ CX, R12 // R12 = &calls[0]
	MOVQ DX, R13 // R13 = n

loop:
	TESTQ R13, R13
	JZ    done
	MOVQ  40(R12), AX // a5 -> stack
	MOVQ  AX, 32(SP)
	MOVQ  48(R12), AX // a6
	MOVQ  AX, 40(SP)
	MOVQ  56(R12), AX // a7
	MOVQ  AX, 48(SP)
	MOVQ  64(R12), AX // a8
	MOVQ  AX, 56(SP)
	MOVQ  8(R12), CX  // a1
	MOVQ  16(R12), DX // a2
	MOVQ  24(R12), R8 // a3
	MOVQ  32(R12), R9 // a4
	MOVQ  0(R12), AX  // fn
	CALL  AX
	ADDQ  $80, R12
	DECQ  R13
	JMP   loop

done:
	ADDQ  $64, SP
	POPQ  R13
	POPQ  R12
	POPQ  BP
	XORL  AX, AX
	RET

GLOBL ·batchReplayPC(SB), NOPTR|RODATA, $8
DATA  ·batchReplayPC(SB)/8, $batchReplay<>(SB)

// batchProbe is a C function for the tests (batch_test.go): it stores
// its eight arguments in batchProbeOut[batchProbeCalls], counts the call, and
// ORs into batchProbeMisalign the stack misalignment its caller left (SP+8,
// the caller's SP before the CALL, must be 0 mod 16). Its stack arguments sit
// above the return address and the 32-byte shadow area.
TEXT batchProbe<>(SB), NOSPLIT|NOFRAME, $0
	LEAQ  8(SP), AX
	ANDQ  $15, AX
	ORQ   AX, ·batchProbeMisalign(SB)
	MOVQ  ·batchProbeCalls(SB), AX
	CMPQ  AX, $4
	JGE   probe_count
	SHLQ  $6, AX
	LEAQ  ·batchProbeOut(SB), R10
	ADDQ  AX, R10
	MOVQ  CX, 0(R10)
	MOVQ  DX, 8(R10)
	MOVQ  R8, 16(R10)
	MOVQ  R9, 24(R10)
	MOVQ  40(SP), AX
	MOVQ  AX, 32(R10)
	MOVQ  48(SP), AX
	MOVQ  AX, 40(R10)
	MOVQ  56(SP), AX
	MOVQ  AX, 48(R10)
	MOVQ  64(SP), AX
	MOVQ  AX, 56(R10)

probe_count:
	INCQ ·batchProbeCalls(SB)
	RET

GLOBL ·batchProbePC(SB), NOPTR|RODATA, $8
DATA  ·batchProbePC(SB)/8, $batchProbe<>(SB)

//go:build (linux || darwin || freebsd || netbsd) && amd64 && !android

#include "textflag.h"

// batchReplay(calls *BatchCall, n uintptr) runs a batch (CallBatch). It is
// called as a C function through the System V call path (syscallN under
// runtime.cgocall), so it runs on the system stack and follows the System V
// AMD64 calling convention: DI holds calls, SI holds n.
//
// calls points at n records of ten words, {fn, a1..a8, fixed}; fixed is
// not read, since System V passes variadic integer arguments like fixed
// ones. Each fn is
// called with a1-a6 in DI, SI, DX, CX, R8, R9 and a7, a8 on the stack; a
// function taking fewer arguments ignores the rest. AL is zeroed, which a
// variadic callee reads as "no vector registers used". R12 and R13 are
// callee-saved, so they survive each call; batchReplay saves and restores
// them, and BP, for its own caller.
//
// Stack alignment: SP is 8 mod 16 on entry (the return address); after the
// three pushes and the 16-byte argument area it is 0 mod 16 at each CALL, as
// the convention requires.
TEXT batchReplay<>(SB), NOSPLIT|NOFRAME, $0
	PUSHQ BP
	MOVQ  SP, BP
	PUSHQ R12
	PUSHQ R13
	SUBQ  $16, SP

	MOVQ DI, R12 // R12 = &calls[0]
	MOVQ SI, R13 // R13 = n

loop:
	TESTQ R13, R13
	JZ    done
	MOVQ  56(R12), AX // a7 -> stack
	MOVQ  AX, 0(SP)
	MOVQ  64(R12), AX // a8 -> stack
	MOVQ  AX, 8(SP)
	MOVQ  8(R12), DI  // a1
	MOVQ  16(R12), SI // a2
	MOVQ  24(R12), DX // a3
	MOVQ  32(R12), CX // a4
	MOVQ  40(R12), R8 // a5
	MOVQ  48(R12), R9 // a6
	MOVQ  0(R12), R10 // fn
	XORL  AX, AX
	CALL  R10
	ADDQ  $80, R12
	DECQ  R13
	JMP   loop

done:
	ADDQ  $16, SP
	POPQ  R13
	POPQ  R12
	POPQ  BP
	XORL  AX, AX
	RET

GLOBL ·batchReplayPC(SB), NOPTR|RODATA, $8
DATA  ·batchReplayPC(SB)/8, $batchReplay<>(SB)

// batchProbe is a C function for the tests (batch_test.go): it stores its
// eight arguments in batchProbeOut[batchProbeCalls], counts the call, and
// ORs into batchProbeMisalign the stack misalignment its caller left (SP+8,
// the caller's SP before the CALL, must be 0 mod 16).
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
	MOVQ  DI, 0(R10)
	MOVQ  SI, 8(R10)
	MOVQ  DX, 16(R10)
	MOVQ  CX, 24(R10)
	MOVQ  R8, 32(R10)
	MOVQ  R9, 40(R10)
	MOVQ  8(SP), AX
	MOVQ  AX, 48(R10)
	MOVQ  16(SP), AX
	MOVQ  AX, 56(R10)

probe_count:
	INCQ ·batchProbeCalls(SB)
	RET

GLOBL ·batchProbePC(SB), NOPTR|RODATA, $8
DATA  ·batchProbePC(SB)/8, $batchProbe<>(SB)

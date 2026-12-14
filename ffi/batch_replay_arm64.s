//go:build (linux || darwin || freebsd || netbsd || windows) && arm64

#include "textflag.h"

// batchReplay(calls *BatchCall, n uintptr) runs a batch (CallBatch). It is
// called as a C function (under runtime.cgocall, or syscall.SyscallN on
// Windows), so it follows AAPCS64: R0 holds calls, R1 holds n.
//
// calls points at n records of ten words, {fn, a1..a8, fixed}. Each fn is
// called with a1-a8 in R0-R7: AAPCS64 passes eight integer arguments in
// registers, so no record needs the stack for its fixed arguments. A
// function taking fewer arguments ignores the rest.
//
// Variadic arguments: Linux, the BSDs and Windows pass them like fixed ones.
// Apple's convention passes each in its own 8-byte stack slot, in order from
// SP, so on darwin and ios the replay also copies a(fixed+1)..a8 to the
// bottom of its frame when fixed is not 0 (it leaves them in the registers
// too, which the callee ignores).
//
// R19 and R20 are callee-saved, so they survive each call; batchReplay saves
// and restores them with the frame pointer and the link register. R18, the
// platform register, is not touched.
//
// Frame: 64 bytes of outgoing stack arguments at 0(RSP), then R29, R30, R19
// and R20. SP is 0 mod 16 on entry and the 96-byte frame keeps it so at each
// call.

#ifdef GOOS_darwin
#define APPLE_VARIADIC
#endif
#ifdef GOOS_ios
#define APPLE_VARIADIC
#endif

TEXT batchReplay<>(SB), NOSPLIT|NOFRAME, $0
	SUB  $96, RSP
	MOVD R29, 64(RSP)
	MOVD R30, 72(RSP)
	MOVD R19, 80(RSP)
	MOVD R20, 88(RSP)
	ADD  $64, RSP, R29

	MOVD R0, R19 // R19 = &calls[0]
	MOVD R1, R20 // R20 = n

loop:
	CBZ R20, done

#ifdef APPLE_VARIADIC
	MOVD 72(R19), R10 // fixed
	CBZ  R10, args
	CMP  $8, R10
	BHS  args         // no variadic argument in the record
	ADD  $8, R19, R11
	ADD  R10<<3, R11  // R11 = &a(fixed+1)
	MOVD RSP, R12     // R12 = the first stack slot
	MOVD $8, R13
	SUB  R10, R13     // R13 = how many variadic arguments

stack:
	MOVD.P 8(R11), R14
	MOVD.P R14, 8(R12)
	SUB    $1, R13
	CBNZ   R13, stack

args:
#endif
	MOVD 8(R19), R0  // a1
	MOVD 16(R19), R1 // a2
	MOVD 24(R19), R2 // a3
	MOVD 32(R19), R3 // a4
	MOVD 40(R19), R4 // a5
	MOVD 48(R19), R5 // a6
	MOVD 56(R19), R6 // a7
	MOVD 64(R19), R7 // a8
	MOVD 0(R19), R9  // fn
	CALL (R9)
	ADD  $80, R19
	SUB  $1, R20
	B    loop

done:
	MOVD 64(RSP), R29
	MOVD 72(RSP), R30
	MOVD 80(RSP), R19
	MOVD 88(RSP), R20
	ADD  $96, RSP
	MOVD $0, R0
	RET

GLOBL ·batchReplayPC(SB), NOPTR|RODATA, $8
DATA  ·batchReplayPC(SB)/8, $batchReplay<>(SB)

// batchProbe is a C function for the tests (batch_test.go): it stores
// its eight register arguments in batchProbeOut[batchProbeCalls] and the
// first eight stack slots in batchProbeStack[batchProbeCalls], counts the
// call, and
// ORs into batchProbeMisalign the stack misalignment its caller left (SP
// must be 0 mod 16 at the call). The assembler addresses the variables
// through R27, which AAPCS64 has the callee preserve, so it is kept in R12.
TEXT batchProbe<>(SB), NOSPLIT|NOFRAME, $0
	MOVD R27, R12
	MOVD RSP, R9
	AND  $15, R9
	MOVD ·batchProbeMisalign(SB), R10
	ORR  R9, R10
	MOVD R10, ·batchProbeMisalign(SB)
	MOVD ·batchProbeCalls(SB), R9
	CMP  $4, R9
	BGE  probe_count
	LSL  $6, R9, R10
	MOVD $·batchProbeOut(SB), R11
	ADD  R10, R11
	MOVD R0, 0(R11)
	MOVD R1, 8(R11)
	MOVD R2, 16(R11)
	MOVD R3, 24(R11)
	MOVD R4, 32(R11)
	MOVD R5, 40(R11)
	MOVD R6, 48(R11)
	MOVD R7, 56(R11)
	MOVD $·batchProbeStack(SB), R11
	ADD  R10, R11
	MOVD 0(RSP), R9
	MOVD R9, 0(R11)
	MOVD 8(RSP), R9
	MOVD R9, 8(R11)
	MOVD 16(RSP), R9
	MOVD R9, 16(R11)
	MOVD 24(RSP), R9
	MOVD R9, 24(R11)
	MOVD 32(RSP), R9
	MOVD R9, 32(R11)
	MOVD 40(RSP), R9
	MOVD R9, 40(R11)
	MOVD 48(RSP), R9
	MOVD R9, 48(R11)
	MOVD 56(RSP), R9
	MOVD R9, 56(R11)
	MOVD ·batchProbeCalls(SB), R9

probe_count:
	ADD  $1, R9
	MOVD R9, ·batchProbeCalls(SB)
	MOVD R12, R27
	RET

GLOBL ·batchProbePC(SB), NOPTR|RODATA, $8
DATA  ·batchProbePC(SB)/8, $batchProbe<>(SB)

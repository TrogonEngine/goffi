// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors
//
// Source of ../environ_freebsd_amd64.syso; rebuild it with gen.sh. See
// ../freebsd.go for why it exists.
//
// The function is never called. Its two GOT loads make the Go linker give
// environ and __progname, which fakecgo defines, a GOT entry and with it a
// dynamic symbol. CMP rather than MOV: the linker turns a MOV from the GOT
// of a symbol it defines into a LEA and then makes no GOT entry.

	.text
	.globl	goffi_fakecgo_environ_got
	.type	goffi_fakecgo_environ_got,@function
goffi_fakecgo_environ_got:
	cmpq	environ@GOTPCREL(%rip), %rax
	cmpq	__progname@GOTPCREL(%rip), %rax
	ret
	.size	goffi_fakecgo_environ_got, .-goffi_fakecgo_environ_got

	.section	.note.GNU-stack,"",@progbits

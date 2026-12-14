// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors
//
// Source of ../environ_freebsd_arm64.syso; rebuild it with gen.sh. See
// ../freebsd.go for why it exists.
//
// The function is never called. Its two GOT loads make the Go linker give
// environ and __progname, which fakecgo defines, a GOT entry and with it a
// dynamic symbol.

	.text
	.globl	goffi_fakecgo_environ_got
	.type	goffi_fakecgo_environ_got,%function
goffi_fakecgo_environ_got:
	adrp	x16, :got:environ
	ldr	x16, [x16, :got_lo12:environ]
	adrp	x16, :got:__progname
	ldr	x16, [x16, :got_lo12:__progname]
	ret
	.size	goffi_fakecgo_environ_got, .-goffi_fakecgo_environ_got

	.section	.note.GNU-stack,"",@progbits

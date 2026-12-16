// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build freebsd && !cgo && !goffi_static

package fakecgo

import (
	"runtime"
	_ "unsafe" // for go:linkname
)

// Supply environ and __progname, because we don't
// link against the standard FreeBSD crt0.o and the
// libc dynamic library needs them.
//
// libc.so.7 refers to both as undefined symbols, and ld-elf.so.1 resolves
// them against the dynamic symbol table of the program; a program that does
// not export them does not start ("ld-elf.so.1: /lib/libc.so.7: Undefined
// symbol "environ""). runtime/cgo exports them with //go:cgo_export_dynamic,
// which the compiler accepts only in cgo-generated code and in packages
// built with -std, so it used to take
// -gcflags=github.com/trogonengine/goffi/internal/fakecgo=-std.
//
// Instead, environ_freebsd_amd64.syso and environ_freebsd_arm64.syso (built
// from environ/ by environ/gen.sh) hold a function that loads the address of
// each symbol from the GOT. For a GOT relocation in a host object, the Go
// linker gives the target a GOT entry and a dynamic symbol (cmd/link:
// adddynrel, AddGotSym, Adddynsym), even when the program defines the target
// itself, as here. The function is never called; environGOT keeps it linked.

//go:linkname _environ environ
//go:linkname _progname __progname

var _environ uintptr
var _progname uintptr

//go:linkname x_environ_got goffi_fakecgo_environ_got
var x_environ_got byte

// environGOT refers to the function in the .syso, and init to environGOT,
// so the linker keeps both.
var environGOT = &x_environ_got

func init() {
	runtime.KeepAlive(environGOT)
}

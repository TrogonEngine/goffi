// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors

//go:build (linux || darwin || freebsd || netbsd) && (amd64 || arm64) && !(android && amd64) && goffi_static && !cgo

package ffi

import (
	"fmt"
	_ "unsafe" // for go:linkname
)

// staticIscgo is true once a cgo runtime is linked in. A CGO_ENABLED=0
// static build has none of its own (internal/fakecgo is a stub under
// goffi_static), so it is false unless another package supplies one.
//
//go:linkname staticIscgo runtime.iscgo
var staticIscgo bool

// errStaticNoCgo is what CallFunction and CallBatch return in a static
// build without a cgo runtime: runtime.cgocall would otherwise end the
// process with "fatal error: cgocall unavailable".
var errStaticNoCgo = fmt.Errorf("%w; calling C needs a cgo runtime (CGO_ENABLED=1)", ErrStaticBuild)

func checkCgoRuntime() error {
	if !staticIscgo {
		return errStaticNoCgo
	}
	return nil
}

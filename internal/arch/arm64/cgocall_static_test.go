// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors

//go:build arm64 && goffi_static && !cgo && !windows

package arm64

import "testing"

// skipWithoutCgocall skips a test that calls C through Execute: with
// -tags goffi_static and cgo off, internal/fakecgo is a stub and
// runtime.cgocall ends the process. ffi.CallFunction returns ErrStaticBuild
// before it gets here; the tests of this package call Execute directly.
func skipWithoutCgocall(t *testing.T) {
	t.Helper()
	if !hasCgocall {
		t.Skip("-tags goffi_static without cgo has no runtime.cgocall to call C with")
	}
}

// hasCgocall is false in this build. It is a variable, not a constant, so
// the code after a skip is not dead to the compiler and the linters.
var hasCgocall = false

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors

//go:build arm64 && !(goffi_static && !cgo && !windows)

package arm64

import "testing"

// skipWithoutCgocall skips a test that calls C through Execute when the
// build has no runtime.cgocall; this build has one (runtime/cgo,
// internal/fakecgo or, on Windows, the runtime itself).
func skipWithoutCgocall(t *testing.T) {}

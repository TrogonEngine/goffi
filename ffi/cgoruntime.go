// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors

//go:build !((linux || darwin || freebsd || netbsd) && (amd64 || arm64) && !(android && amd64) && !cgo && (nofakecgo || goffi_static))

package ffi

// checkCgoRuntime reports whether runtime.cgocall can work. Here goffi links
// a cgo runtime itself (runtime/cgo or internal/fakecgo), or needs none; see
// cgoruntime_nofakecgo.go for the build that relies on another package and
// cgoruntime_static.go for the static build, which has none.
func checkCgoRuntime() error { return nil }

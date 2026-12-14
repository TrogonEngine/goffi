// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors

//go:build cgo && !goffi_static && (amd64 || arm64) && ((linux && (android || !goffi_dynimport) && !(android && amd64)) || (freebsd && !goffi_dynimport && (amd64 || goffi_cgo_dl)))

package syscall

import "github.com/go-webgpu/goffi/internal/dl"

// errnoFnAddr is the errno accessor's address, taken through cgo once:
// Bionic's __errno on Android, __error on FreeBSD, __errno_location on glibc
// and musl.
var errnoFnAddr = dl.ErrnoAddr()

// ErrnoFnAddr returns the errno accessor's address. It is never zero here: the
// accessor is linked in, so a C library without it fails the link.
func ErrnoFnAddr() uintptr {
	return errnoFnAddr
}

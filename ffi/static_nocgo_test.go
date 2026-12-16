// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors

//go:build goffi_static && !cgo && (linux || darwin || freebsd || netbsd) && (amd64 || arm64) && !(android && amd64)

package ffi_test

import (
	"errors"
	"testing"
	"unsafe"

	"github.com/trogonengine/goffi/ffi"
	"github.com/trogonengine/goffi/types"
)

// notCode stands in for a C function pointer. The calls below must stop
// before anything jumps to it.
var notCode [16]byte

// A CGO_ENABLED=0 static build has no cgo runtime, so a call into C returns
// ErrStaticBuild instead of ending the process in runtime.cgocall.
func TestStaticBuild_CallsReturnErrStaticBuild(t *testing.T) {
	var cif types.CallInterface
	if err := ffi.PrepareCallInterface(&cif, types.DefaultCall, types.VoidTypeDescriptor, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := ffi.CallFunction(&cif, unsafe.Pointer(&notCode), nil, nil); !errors.Is(err, ffi.ErrStaticBuild) {
		t.Fatalf("CallFunction error = %v, want errors.Is(..., ErrStaticBuild)", err)
	}
	if err := ffi.CallBatch([]ffi.BatchCall{{Fn: unsafe.Pointer(&notCode)}}); !errors.Is(err, ffi.ErrStaticBuild) {
		t.Fatalf("CallBatch error = %v, want errors.Is(..., ErrStaticBuild)", err)
	}
}

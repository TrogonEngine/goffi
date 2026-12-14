// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors

//go:build goffi_static

package ffi

import (
	"errors"
	"testing"
)

// skipIfStatic skips t when err is ErrStaticBuild: a -tags goffi_static
// build loads no library, and without cgo it cannot call C either
// (checkCgoRuntime). The tests that need either skip with the reason
// instead of failing; static_test.go and static_nocgo_test.go check the
// errors themselves.
func skipIfStatic(t testing.TB, err error) {
	t.Helper()
	if errors.Is(err, ErrStaticBuild) {
		t.Skipf("not in this build: %v", err)
	}
}

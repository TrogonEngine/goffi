// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors

//go:build !goffi_static

package ffi

import "testing"

// skipIfStatic skips t when err says the build has no dynamic loading or
// cannot call C (-tags goffi_static). Every other build loads libraries and
// calls C, so here it does nothing; see static_skip_static_test.go.
func skipIfStatic(t testing.TB, err error) {}

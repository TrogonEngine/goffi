// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors

package ffi

import (
	"math"
	"runtime"
	"testing"
	"unsafe"

	"github.com/trogonengine/goffi/types"
)

// Calls whose arguments are all scalars and fit in registers mix the two
// register classes: each class is filled in argument order, independently of
// the other. These check that order with C functions that take an integer
// and a double in either order, and one that takes six mixed arguments.

func TestRegisterArgsMixedClasses(t *testing.T) {
	handle, err := LoadLibrary(systemLibM(t))
	if err != nil {
		skipIfStatic(t, err)
		t.Fatalf("LoadLibrary: %v", err)
	}
	defer FreeLibrary(handle)
	cc := systemConvention()

	// double ldexp(double x, int exp): double first, then int.
	ldexp, err := GetSymbol(handle, "ldexp")
	if err != nil {
		t.Fatalf("GetSymbol(ldexp): %v", err)
	}
	var cif types.CallInterface
	if err = PrepareCallInterface(&cif, cc, types.DoubleTypeDescriptor,
		[]*types.TypeDescriptor{types.DoubleTypeDescriptor, types.SInt32TypeDescriptor}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		x   float64
		exp int32
	}{{3, -2}, {-1.5, 10}, {0.75, 0}} {
		x, exp := c.x, c.exp
		var got float64
		if _, err = CallFunction(&cif, ldexp, unsafe.Pointer(&got),
			[]unsafe.Pointer{unsafe.Pointer(&x), unsafe.Pointer(&exp)}); err != nil {
			t.Fatal(err)
		}
		if want := math.Ldexp(x, int(exp)); got != want {
			t.Errorf("ldexp(%v, %d) = %v, want %v", x, exp, got, want)
		}
	}

	// double jn(int n, double x): int first, then double. The C runtime of
	// Windows calls it _jn.
	name := "jn"
	if runtime.GOOS == "windows" {
		name = "_jn"
	}
	jn, err := GetSymbol(handle, name)
	if err != nil {
		t.Fatalf("GetSymbol(%s): %v", name, err)
	}
	if err = PrepareCallInterface(&cif, cc, types.DoubleTypeDescriptor,
		[]*types.TypeDescriptor{types.SInt32TypeDescriptor, types.DoubleTypeDescriptor}); err != nil {
		t.Fatal(err)
	}
	n, x := int32(2), 1.5
	var got float64
	if _, err = CallFunction(&cif, jn, unsafe.Pointer(&got),
		[]unsafe.Pointer{unsafe.Pointer(&n), unsafe.Pointer(&x)}); err != nil {
		t.Fatal(err)
	}
	if want := math.Jn(int(n), x); math.Abs(got-want) > 1e-12 {
		t.Errorf("jn(%d, %v) = %v, want %v", n, x, got, want)
	}
}

// snprintf with six arguments of both classes, interleaved: buf, size and
// format, then an int, a double and an int. (A double passed to a variadic
// function also needs the vector register count, which is checked here too.)
func TestRegisterArgsInterleavedVariadic(t *testing.T) {
	if runtime.GOOS == "darwin" && runtime.GOARCH == "arm64" {
		t.Skip("Apple arm64 passes variadic arguments on the stack")
	}
	if runtime.GOOS == "windows" {
		t.Skip("msvcrt snprintf is _snprintf; the System V and AAPCS64 register order is what this checks")
	}
	handle, err := LoadLibrary(systemLibC(t))
	if err != nil {
		skipIfStatic(t, err)
		t.Fatalf("LoadLibrary: %v", err)
	}
	defer FreeLibrary(handle)
	sym, err := GetSymbol(handle, "snprintf")
	if err != nil {
		t.Fatalf("GetSymbol(snprintf): %v", err)
	}
	var cif types.CallInterface
	if err = PrepareVariadicCallInterface(&cif, types.UnixCallingConvention, 3, types.SInt32TypeDescriptor,
		[]*types.TypeDescriptor{
			types.PointerTypeDescriptor, types.UInt64TypeDescriptor, types.PointerTypeDescriptor,
			types.SInt32TypeDescriptor, types.DoubleTypeDescriptor, types.SInt64TypeDescriptor,
		}); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 64)
	p, size := unsafe.Pointer(&buf[0]), uint64(len(buf))
	format := unsafe.Pointer(unsafe.StringData("%d %.2f %lld\x00"))
	a, b, c := int32(-7), 2.25, int64(-1)<<40
	var ret int32
	if _, err = CallFunction(&cif, sym, unsafe.Pointer(&ret), []unsafe.Pointer{
		unsafe.Pointer(&p), unsafe.Pointer(&size), unsafe.Pointer(&format),
		unsafe.Pointer(&a), unsafe.Pointer(&b), unsafe.Pointer(&c),
	}); err != nil {
		t.Fatal(err)
	}
	const want = "-7 2.25 -1099511627776"
	if got := string(buf[:ret]); got != want {
		t.Errorf("snprintf wrote %q, want %q", got, want)
	}
}

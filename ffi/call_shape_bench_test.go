// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors

//go:build (linux || darwin || freebsd || windows) && (amd64 || arm64) && !android && !goffi_static

package ffi

import (
	"math"
	"testing"
	"unsafe"

	"github.com/trogonengine/goffi/types"
)

// Eight arguments of both classes, interleaved and with narrow integers:
// every register of the call is used, and each class keeps its own order.
func TestCallShapeMix8(t *testing.T) {
	i8, u16, i32, i64 := types.SInt8TypeDescriptor, types.UInt16TypeDescriptor,
		types.SInt32TypeDescriptor, types.SInt64TypeDescriptor
	f32, f64 := types.FloatTypeDescriptor, types.DoubleTypeDescriptor
	for _, c := range []struct {
		a int64
		b float64
		c int32
		d float32
		e int8
		f float64
		g uint16
		h float32
	}{
		{1, 2, 3, 4, 5, 6, 7, 8},
		{-1 << 40, -0.5, -3, -0.25, -128, 1e10, 65535, -8.5},
		{math.MaxInt32, 1.0 / 3, math.MinInt32, 3.5, 127, -2, 1, 0},
	} {
		var got float64
		if err := callStackFunc(t, "mix8", f64, unsafe.Pointer(&got),
			[]*types.TypeDescriptor{i64, f64, i32, f32, i8, f64, u16, f32},
			[]unsafe.Pointer{unsafe.Pointer(&c.a), unsafe.Pointer(&c.b), unsafe.Pointer(&c.c), unsafe.Pointer(&c.d),
				unsafe.Pointer(&c.e), unsafe.Pointer(&c.f), unsafe.Pointer(&c.g), unsafe.Pointer(&c.h)}); err != nil {
			t.Fatal(err)
		}
		want := float64(c.a) + 2*c.b + 3*float64(c.c) + 4*float64(c.d) + 5*float64(c.e) + 6*c.f +
			7*float64(c.g) + 8*float64(c.h)
		if got != want {
			t.Errorf("mix8(%+v) = %v, want %v", c, got, want)
		}
	}
}

// Eight int64: all in registers on arm64, two on the stack on System V
// amd64, four on Win64.
func TestCallShapeI64x8(t *testing.T) {
	var a [8]int64
	vals := make([]unsafe.Pointer, len(a))
	var want int64
	for i := range a {
		a[i] = int64(i+1) * -0x1_0000_0001
		vals[i] = unsafe.Pointer(&a[i])
		want += int64(i+1) * a[i]
	}
	var got int64
	if err := callStackFunc(t, "i64x8", types.SInt64TypeDescriptor, unsafe.Pointer(&got),
		repeatType(types.SInt64TypeDescriptor, 8), vals); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("i64x8 = %d, want %d", got, want)
	}
}

// BenchmarkCallShape measures CallFunction for argument lists of different
// shapes against the C test library: all in registers, some on the stack,
// a struct among scalars. Each platform's call path decides per shape how
// much work placing the arguments takes, so a change to one shape shows here
// next to the others.
func BenchmarkCallShape(b *testing.B) {
	i8, u16, i32, i64 := types.SInt8TypeDescriptor, types.UInt16TypeDescriptor,
		types.SInt32TypeDescriptor, types.SInt64TypeDescriptor
	f32, f64 := types.FloatTypeDescriptor, types.DoubleTypeDescriptor
	pairI32U32 := &types.TypeDescriptor{Size: 8, Alignment: 4, Kind: types.StructType,
		Members: []*types.TypeDescriptor{i32, types.UInt32TypeDescriptor}}

	var (
		w64          [8]int64
		w32          [10]int32
		wf32         [10]float32
		a64, f       = int64(3), 2.5
		c32, d32     = int32(-4), float32(0.5)
		e8, g16, h32 = int8(-7), uint16(9), float32(1.25)
		s8, s16      = int8(-3), int16(300)
		pair         = [2]int32{5, 6}
	)
	for i := range w64 {
		w64[i] = int64(i + 1)
	}
	for i := range w32 {
		w32[i], wf32[i] = int32(i+1), float32(i+1)
	}
	ptrs := func(n int, at func(int) unsafe.Pointer) []unsafe.Pointer {
		p := make([]unsafe.Pointer, n)
		for i := range p {
			p[i] = at(i)
		}
		return p
	}
	cases := []struct {
		name, fn string
		ret      *types.TypeDescriptor
		args     []*types.TypeDescriptor
		vals     []unsafe.Pointer
	}{
		{"i64x8", "i64x8", i64, repeatType(i64, 8),
			ptrs(8, func(i int) unsafe.Pointer { return unsafe.Pointer(&w64[i]) })},
		{"mix8", "mix8", f64, []*types.TypeDescriptor{i64, f64, i32, f32, i8, f64, u16, f32},
			[]unsafe.Pointer{unsafe.Pointer(&a64), unsafe.Pointer(&f), unsafe.Pointer(&c32), unsafe.Pointer(&d32),
				unsafe.Pointer(&e8), unsafe.Pointer(&f), unsafe.Pointer(&g16), unsafe.Pointer(&h32)}},
		{"i32x10", "stack_i32x10", i64, repeatType(i32, 10),
			ptrs(10, func(i int) unsafe.Pointer { return unsafe.Pointer(&w32[i]) })},
		{"f32x10", "stack_f32x10", f32, repeatType(f32, 10),
			ptrs(10, func(i int) unsafe.Pointer { return unsafe.Pointer(&wf32[i]) })},
		{"i64x8_i8_i16", "narrow_stack", i64,
			append(repeatType(i64, 8), i8, types.SInt16TypeDescriptor),
			append(ptrs(8, func(i int) unsafe.Pointer { return unsafe.Pointer(&w64[i]) }),
				unsafe.Pointer(&s8), unsafe.Pointer(&s16))},
		{"struct8_i64", "take_struct_and_int", i64, []*types.TypeDescriptor{pairI32U32, i64},
			[]unsafe.Pointer{unsafe.Pointer(&pair), unsafe.Pointer(&a64)}},
	}
	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			if structTestLibSkip != "" {
				b.Skip(structTestLibSkip)
			}
			fn, err := GetSymbol(structTestLib, c.fn)
			if err != nil {
				b.Fatal(err)
			}
			var cif types.CallInterface
			if err := PrepareCallInterface(&cif, types.DefaultCall, c.ret, c.args); err != nil {
				b.Fatal(err)
			}
			var ret [8]byte
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				if _, err := CallFunction(&cif, fn, unsafe.Pointer(&ret), c.vals); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

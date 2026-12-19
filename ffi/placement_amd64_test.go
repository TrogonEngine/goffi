//go:build (linux || darwin || freebsd) && amd64 && !android

package ffi

import (
	"reflect"
	"sync"
	"testing"
	"unsafe"

	"github.com/trogonengine/goffi/types"
)

func BenchmarkClosureDispatch(b *testing.B) {
	var cif types.CallInterface
	u := types.UInt64TypeDescriptor
	if err := PrepareCallInterface(&cif, types.UnixCallingConvention, u, []*types.TypeDescriptor{u, u, u, u, u, u, u, u}); err != nil {
		b.Fatal(err)
	}
	ptr, err := NewClosure(&cif, func(ret unsafe.Pointer, args []unsafe.Pointer) {
		*(*uint64)(ret) = *(*uint64)(args[0]) + *(*uint64)(args[7])
	})
	if err != nil {
		b.Fatal(err)
	}
	var frame [callbackStackBase + 2]uintptr
	frame[callbackSSERegs] = 10
	frame[callbackStackBase+1] = 20
	a := callbackArgs{index: callbackIndex(ptr), args: unsafe.Pointer(&frame)}
	for b.Loop() {
		callbackWrap(&a)
	}
	if a.result != 30 {
		b.Fatal(a.result)
	}
}

func BenchmarkStructClasses(b *testing.B) {
	typ := reflect.TypeOf(struct {
		A [2]float32
		B struct {
			X uint32
			Y float32
		}
	}{})
	for b.Loop() {
		callbackStructClasses(typ)
	}
}

func TestNestedCallbackClasses(t *testing.T) {
	type mixed struct {
		I uint32
		F float32
	}
	for _, tc := range []struct {
		v    any
		want [2]bool
	}{
		{struct {
			A mixed
			B [2]float32
		}{}, [2]bool{false, true}},
		{struct {
			A [2]float32
			B mixed
		}{}, [2]bool{true, false}},
		{struct {
			A float64
			B [2]float32
		}{}, [2]bool{true, true}},
	} {
		got, n, memory := callbackStructClasses(reflect.TypeOf(tc.v))
		if n != 2 || memory || got != tc.want {
			t.Errorf("%T: classes %v, n=%d, memory=%v", tc.v, got, n, memory)
		}
	}
}

func TestClosureConcurrentRegisterAndStackArgs(t *testing.T) {
	var cif types.CallInterface
	u := types.UInt64TypeDescriptor
	if err := PrepareCallInterface(&cif, types.UnixCallingConvention, u, []*types.TypeDescriptor{u, u, u, u, u, u, u, u}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			ptr, err := NewClosure(&cif, func(ret unsafe.Pointer, args []unsafe.Pointer) {
				*(*uint64)(ret) = uint64(i) + *(*uint64)(args[6]) + *(*uint64)(args[7])
			})
			if err != nil {
				t.Error(err)
				return
			}
			for j := range 32 {
				var frame [callbackStackBase + 2]uintptr
				frame[callbackStackBase], frame[callbackStackBase+1] = uintptr(i), uintptr(j)
				a := callbackArgs{index: callbackIndex(ptr), args: unsafe.Pointer(&frame)}
				callbackWrap(&a)
				if a.result != uintptr(i*2+j) {
					t.Errorf("closure %d iteration %d returned %d", i, j, a.result)
					return
				}
			}
		})
	}
	wg.Wait()
}

func TestClosureReentrantWordCopies(t *testing.T) {
	u := types.UInt64TypeDescriptor
	cif := prepClosure(t, u, types.UInt8TypeDescriptor, u)
	var idx uintptr
	invoke := func(a, b uintptr) uintptr {
		var frame [callbackStackBase]uintptr
		frame[callbackSSERegs], frame[callbackSSERegs+1] = a, b
		call := callbackArgs{index: idx, args: unsafe.Pointer(&frame)}
		callbackWrap(&call)
		if frame[callbackSSERegs] != a || frame[callbackSSERegs+1] != b {
			t.Fatal("closure mutated caller frame")
		}
		return call.result
	}
	ptr, err := NewClosure(cif, func(ret unsafe.Pointer, args []unsafe.Pointer) {
		if uintptr(args[0])%8 != 0 || uintptr(args[1])%8 != 0 || args[0] == args[1] {
			t.Fatal("argument slots must be aligned and distinct")
		}
		first, second := (*uint64)(args[0]), (*uint64)(args[1])
		if *first > 255 {
			t.Fatal("narrow argument has stale high bytes")
		}
		if *first == 1 {
			*first = 100
			if got := invoke(2, 17); got != 19 {
				t.Fatalf("nested call returned %d", got)
			}
			if *first != 100 || *second != 11 {
				t.Fatal("nested call changed outer arguments")
			}
		}
		*(*uint64)(ret) = *first + *second
	})
	if err != nil {
		t.Fatal(err)
	}
	idx = callbackIndex(ptr)
	if got := invoke(0xff01, 11); got != 111 {
		t.Fatalf("outer call returned %d", got)
	}
}

func TestClosureMixedWordSpills(t *testing.T) {
	// Exhaust both register banks, then spill one narrow value from each.
	u, f := types.UInt16TypeDescriptor, types.FloatTypeDescriptor
	cif := prepClosure(t, types.UInt64TypeDescriptor, u, f, u, f, u, f, u, f, u, f, u, f, u, f, f, f)
	var frame [callbackStackBase + 2]uintptr
	for i := range 6 {
		frame[callbackSSERegs+i] = 0xffff0000 | uintptr(i+1)
	}
	for i := range 8 {
		frame[i] = 0xffffffff00000000 | uintptr(101+i)
	}
	frame[callbackStackBase] = 0xffff0007
	frame[callbackStackBase+1] = 0xffffffff0000006d
	want := [...]uintptr{1, 101, 2, 102, 3, 103, 4, 104, 5, 105, 6, 106, 7, 107, 108, 109}
	ptr, err := NewClosure(cif, func(ret unsafe.Pointer, args []unsafe.Pointer) {
		for i, w := range want {
			if got := *(*uintptr)(args[i]); got != w {
				t.Errorf("argument %d = %#x, want %#x", i, got, w)
			}
		}
		*(*uintptr)(ret) = 42
	})
	if err != nil {
		t.Fatal(err)
	}
	call := callbackArgs{index: callbackIndex(ptr), args: unsafe.Pointer(&frame)}
	callbackWrap(&call)
	if call.result != 42 {
		t.Fatalf("result = %d, want 42", call.result)
	}
}

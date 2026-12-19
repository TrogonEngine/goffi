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

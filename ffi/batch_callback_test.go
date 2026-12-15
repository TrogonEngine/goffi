//go:build (linux || darwin || freebsd || netbsd || windows) && (amd64 || arm64) && !(android && amd64)

package ffi

import (
	"slices"
	"testing"
	"unsafe"
)

// batchGrowStack uses enough goroutine stack to make the runtime move it.
//
//go:noinline
func batchGrowStack(n int) int {
	var pad [256]byte
	pad[n%256] = byte(n)
	if n == 0 {
		return int(pad[0])
	}
	return batchGrowStack(n-1) + int(pad[n%256])
}

// A function in a batch may call back into Go, and the callback may grow and
// move the goroutine stack: the batch, on the heap, is unaffected, and the
// calls after it still run, in order.
func TestCallBatchCallback(t *testing.T) {
	qsort := batchSymbol(t, "qsort")
	var compares int
	cmp := NewCallback(func(a, b unsafe.Pointer) uintptr { // uintptr: Windows callbacks return a full word
		compares++
		if compares == 1 {
			batchGrowStack(4096)
		}
		x, y := *(*int32)(a), *(*int32)(b)
		switch {
		case x < y:
			return ^uintptr(0) // -1 in the int the comparator returns
		case x > y:
			return 1
		}
		return 0
	})
	data := [][]int32{{5, 3, 9, 1}, {42, -7, 0}, {8, 8, 1, 2, 3}}
	var calls []BatchCall
	for i := range data {
		data[i] = slices.Clone(data[i])
		calls = append(calls, BatchCall{Fn: qsort, Args: [8]uintptr{
			uintptr(unsafe.Pointer(&data[i][0])), uintptr(len(data[i])), 4, cmp,
		}})
	}
	if err := CallBatch(calls); err != nil {
		t.Fatal(err)
	}
	for i, d := range data {
		if !slices.IsSorted(d) {
			t.Errorf("array %d not sorted: %v", i, d)
		}
	}
	if compares == 0 {
		t.Error("comparator never called")
	}
}

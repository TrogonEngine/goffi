//go:build ((linux || darwin || freebsd || netbsd || windows) && (amd64 || arm64))

package ffi

import (
	"testing"
	"unsafe"
)

func probeFn() unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&batchProbePC)) }

// The replay routine calls each function with all eight argument words in
// the places the platform's convention gives them (registers, then stack
// slots), in order, with the stack aligned as the convention requires.
func TestCallBatchPassesEveryArgument(t *testing.T) {
	batchProbeOut, batchProbeCalls, batchProbeMisalign = [4][8]uint64{}, 0, 0
	calls := make([]BatchCall, 3)
	for i := range calls {
		calls[i].Fn = probeFn()
		for j := range calls[i].Args {
			calls[i].Args[j] = uintptr(uint64(i+1)<<56 | uint64(j+1)<<32 | 0xFFFF_FFFF)
		}
	}
	if err := CallBatch(calls); err != nil {
		t.Fatal(err)
	}
	if batchProbeCalls != 3 {
		t.Fatalf("replay made %d calls, want 3", batchProbeCalls)
	}
	for i := range calls {
		for j, a := range calls[i].Args {
			if batchProbeOut[i][j] != uint64(a) {
				t.Errorf("call %d argument %d = %#x, want %#x", i, j, batchProbeOut[i][j], a)
			}
		}
	}
	if batchProbeMisalign != 0 {
		t.Errorf("stack misaligned by %d at a call", batchProbeMisalign)
	}
}

// A long batch makes every call exactly once, in order.
func TestCallBatchLong(t *testing.T) {
	batchProbeOut, batchProbeCalls = [4][8]uint64{}, 0
	calls := make([]BatchCall, 10_000)
	for i := range calls {
		calls[i].Fn = probeFn()
		calls[i].Args[0] = uintptr(i)
	}
	if err := CallBatch(calls); err != nil {
		t.Fatal(err)
	}
	if batchProbeCalls != uint64(len(calls)) {
		t.Fatalf("replay made %d calls, want %d", batchProbeCalls, len(calls))
	}
	for i := range batchProbeOut {
		if batchProbeOut[i][0] != uint64(i) {
			t.Errorf("call %d got record %d", i, batchProbeOut[i][0])
		}
	}
}

// CallBatch allocates nothing per call.
func TestCallBatchAllocs(t *testing.T) {
	calls := make([]BatchCall, 64)
	for i := range calls {
		calls[i].Fn = probeFn()
	}
	if n := testing.AllocsPerRun(100, func() { _ = CallBatch(calls) }); n != 0 {
		t.Errorf("CallBatch allocates %v times per batch, want 0", n)
	}
}

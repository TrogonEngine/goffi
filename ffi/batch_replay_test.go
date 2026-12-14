//go:build (linux || darwin || freebsd || netbsd || windows) && (amd64 || arm64) && !(android && amd64)

package ffi

import (
	"testing"
	"unsafe"
)

func probeFn() unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&batchProbePC)) }

// requireCgoRuntime skips a test that calls C in a build without a cgo
// runtime (a CGO_ENABLED=0 static build), where CallBatch returns an error;
// static_nocgo_test.go checks that error.
func requireCgoRuntime(t *testing.T) {
	t.Helper()
	if err := checkCgoRuntime(); err != nil {
		t.Skip(err)
	}
}

// The replay routine calls each function with all eight argument words in
// the places the platform's convention gives them (registers, then stack
// slots), in order, with the stack aligned as the convention requires.
func TestCallBatchPassesEveryArgument(t *testing.T) {
	requireCgoRuntime(t)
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
	requireCgoRuntime(t)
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
	requireCgoRuntime(t)
	calls := make([]BatchCall, 64)
	for i := range calls {
		calls[i].Fn = probeFn()
	}
	if n := testing.AllocsPerRun(100, func() { _ = CallBatch(calls) }); n != 0 {
		t.Errorf("CallBatch allocates %v times per batch, want 0", n)
	}
}

// The replay routine passes the variadic arguments of a record with
// FixedArgs set where the convention wants them: on Apple arm64 each in its
// own 8-byte stack slot from SP, elsewhere in the same places as fixed ones.
func TestCallBatchVariadicPlacement(t *testing.T) {
	requireCgoRuntime(t)
	for fixed := 0; fixed <= 8; fixed++ {
		batchProbeOut, batchProbeStack, batchProbeCalls, batchProbeMisalign = [4][8]uint64{}, [4][8]uint64{}, 0, 0
		calls := make([]BatchCall, 2)
		for i := range calls {
			calls[i].Fn = probeFn()
			calls[i].FixedArgs = fixed
			for j := range calls[i].Args {
				calls[i].Args[j] = uintptr(uint64(fixed+1)<<48 | uint64(i+1)<<40 | uint64(j+1))
			}
		}
		if err := CallBatch(calls); err != nil {
			t.Fatal(err)
		}
		if batchProbeCalls != 2 {
			t.Fatalf("fixed %d: replay made %d calls, want 2", fixed, batchProbeCalls)
		}
		for i := range calls {
			for j, a := range calls[i].Args {
				if batchProbeOut[i][j] != uint64(a) {
					t.Errorf("fixed %d: call %d argument %d in its register = %#x, want %#x",
						fixed, i, j, batchProbeOut[i][j], a)
				}
			}
			if !appleVariadicStack || fixed == 0 {
				continue
			}
			for j := fixed; j < len(calls[i].Args); j++ {
				if got, want := batchProbeStack[i][j-fixed], uint64(calls[i].Args[j]); got != want {
					t.Errorf("fixed %d: call %d argument %d in stack slot %d = %#x, want %#x",
						fixed, i, j, j-fixed, got, want)
				}
			}
		}
		if batchProbeMisalign != 0 {
			t.Errorf("fixed %d: stack misaligned by %d at a call", fixed, batchProbeMisalign)
		}
	}
}

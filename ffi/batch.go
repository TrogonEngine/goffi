package ffi

import (
	"runtime"
	"sync"
	"unsafe"

	"github.com/trogonengine/goffi/types"
)

// BatchCall is one call of a batch: a C function that returns nothing, or
// whose result the caller ignores, taking up to eight integer or pointer
// arguments. Each argument is one word in Args, in order; a function taking
// fewer arguments ignores the rest. Narrow integers are passed in the low
// bits of their word, extended as the function's type requires (zero for
// unsigned, sign for signed).
//
// For a variadic function (printf, ioctl, fcntl), FixedArgs is the number of
// arguments before the "...": Args[:FixedArgs] are the fixed ones and the
// rest are the variadic ones. It is 0 for a function that is not variadic.
// Only Apple's arm64 convention passes the two kinds differently, but set it
// on every platform.
//
// The layout is fixed, since the replay routines read it: Fn at offset 0,
// Args[i] at offset 8+8*i, FixedArgs at 72, 80 bytes in all (on the 64-bit
// platforms, the only ones with a replay routine).
type BatchCall struct {
	Fn        unsafe.Pointer
	Args      [8]uintptr
	FixedArgs int
}

// CallBatch calls each function of calls in order, on the calling thread,
// with one transition into C for the whole batch instead of one per call:
// the call frame preparation and runtime.cgocall's switch to the system
// stack are paid once. It suits a long run of small calls whose results are
// not needed in between, such as recording commands into a graphics API's
// command buffer.
//
// Each argument is passed in an integer register, or for System V AMD64's
// seventh and eighth and the Microsoft x64 convention's fifth to eighth, in
// its stack slot, as the platform's C calling convention places an integer
// or pointer argument. Floating-point and struct arguments are not
// supported: pass a pointer to them instead. Results and errno are not
// returned. A variadic function takes its integer and pointer arguments with
// FixedArgs set: on macOS arm64, where Apple's convention puts every
// variadic argument in its own 8-byte stack slot, the replay passes
// Args[FixedArgs:] there; elsewhere they go where fixed arguments go.
//
// A pointer argument stored in Args is a uintptr, so the garbage collector
// neither sees it nor keeps its target alive: the caller keeps every Go
// object an argument points to reachable until CallBatch returns, and such
// an object must not move (heap memory, not the stack of a goroutine).
// calls itself is moved to the heap by CallBatch's signature. The functions
// may call back into Go, as with CallFunction.
//
// Platforms with a replay routine (amd64 and arm64 on Linux, macOS, FreeBSD,
// NetBSD and Windows, and arm64 on Android) run the batch in one call.
// Elsewhere the functions are called one at a time through CallFunction, so
// CallBatch returns the error CallFunction returns there
// (types.ErrUnsupportedArchitecture on every such platform goffi builds for
// today). CallBatch returns an error only when the platform cannot call C at
// all, or when the binary has no cgo runtime to call it through
// (ErrNoCgoRuntime, or ErrStaticBuild in a CGO_ENABLED=0 static build).
func CallBatch(calls []BatchCall) error {
	if len(calls) == 0 {
		return nil
	}
	// As in CallFunction: without a cgo runtime (-tags nofakecgo alone, or a
	// CGO_ENABLED=0 static build) runtime.cgocall is a fatal error.
	if err := checkCgoRuntime(); err != nil {
		return err
	}
	if batchReplaySupported {
		// Keep calls on the heap: replayBatch hands its address to C as an
		// integer, and a goroutine stack can move during a callback.
		if batchAlwaysFalse {
			batchSink = calls
		}
		replayBatch(uintptr(unsafe.Pointer(unsafe.SliceData(calls))), uintptr(len(calls)))
		runtime.KeepAlive(calls)
		return nil
	}
	return callBatchEach(calls)
}

// batchSink is only ever written, under batchAlwaysFalse: the store makes
// calls escape to the heap, so the C side never sees a goroutine stack
// address.
var (
	batchAlwaysFalse bool
	batchSink        []BatchCall //nolint:unused // written to force calls onto the heap; never read
)

// batchCIF is void(u64 × 8), the signature callBatchEach calls every
// function with. Passing a function more arguments than it takes is
// harmless in the supported 64-bit C conventions: the caller places and
// removes them, and the callee never reads them.
var (
	batchCIF     types.CallInterface
	batchCIFOnce sync.Once
	batchCIFErr  error
)

// callBatchEach is the generic path: one CallFunction per call.
func callBatchEach(calls []BatchCall) error {
	batchCIFOnce.Do(func() {
		u := types.UInt64TypeDescriptor
		batchCIFErr = PrepareCallInterface(&batchCIF, types.DefaultCall, types.VoidTypeDescriptor,
			[]*types.TypeDescriptor{u, u, u, u, u, u, u, u})
	})
	if batchCIFErr != nil {
		return batchCIFErr
	}
	var avalue [8]unsafe.Pointer // escapes once per batch, not once per call
	for i := range calls {
		c := &calls[i]
		for j := range c.Args {
			avalue[j] = unsafe.Pointer(&c.Args[j])
		}
		if _, err := CallFunction(&batchCIF, c.Fn, nil, avalue[:]); err != nil {
			return err
		}
	}
	return nil
}

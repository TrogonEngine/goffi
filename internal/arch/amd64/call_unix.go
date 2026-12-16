//go:build amd64 && (linux || darwin || freebsd || netbsd)

// Unix implementation using System V AMD64 ABI (Linux, macOS, FreeBSD, etc.)
// The argument layout is layout_sysv.go; this file places the values.

package amd64

import (
	"fmt"
	"math"
	"runtime"
	"unsafe"

	gosyscall "github.com/trogonengine/goffi/internal/syscall"
	"github.com/trogonengine/goffi/types"
)

// loadWord returns the n (1-8) bytes at p in the low bytes of a word. It reads
// exactly n bytes: p points into the caller's value, which may end there.
func loadWord(p unsafe.Pointer, n uintptr) uintptr {
	var w uintptr
	copy((*[8]byte)(unsafe.Pointer(&w))[:n], unsafe.Slice((*byte)(p), n))
	return w
}

// smallStackWords is how many stack words a call places without allocating.
const smallStackWords = 16

// smallArgs is how many arguments a call places without allocating.
const smallArgs = 16

// scalarsOnly reports whether every argument of cif is a scalar and the
// result does not come back through memory. A scalar takes the next register
// of its class (six general, eight vector) or, once those are gone, the next
// stack word, so placing it needs no classification. That is most calls, and
// executeScalars makes them without Execute's placements. With at most
// sysvGPRs+smallStackWords arguments, at most smallStackWords go on the
// stack.
func scalarsOnly(cif *types.CallInterface) bool {
	if len(cif.ArgTypes) > sysvGPRs+smallStackWords {
		return false
	}
	if cif.ReturnType.Kind == types.StructType && sysvMemoryClass(cif.ReturnType) {
		return false
	}
	for _, t := range cif.ArgTypes {
		// Hand-built call interfaces can specify nonstandard sizes and
		// alignments. Keep the general path's bounds and placement checks.
		if t == nil || t.Kind <= types.VoidType || t.Kind > types.PointerType || t.Kind == types.StructType ||
			t.Alignment > 8 || t.Size > 8 {
			return false
		}
	}
	return true
}

// executeScalars is Execute for any other call scalarsOnly accepts. The registers
// and stack words go in the order Execute gives them otherwise: each
// register class in argument order, then the stack in argument order.
func (i *Implementation) executeScalars(
	cif *types.CallInterface,
	fn unsafe.Pointer,
	rvalue unsafe.Pointer,
	avalue []unsafe.Pointer,
	errnoFn uintptr,
) (cerrno uintptr, err error) {
	var (
		gpr        [sysvGPRs]uintptr
		sse        [sysvSSEs]float64
		stack      [smallStackWords]uintptr
		ng, ns, nw int
	)
	for idx, t := range cif.ArgTypes {
		w := scalarWord(t, avalue[idx])
		if t.Kind == types.FloatType || t.Kind == types.DoubleType {
			if ns < sysvSSEs {
				*(*uintptr)(unsafe.Pointer(&sse[ns])) = w
				ns++
				continue
			}
		} else if ng < sysvGPRs {
			gpr[ng] = w
			ng++
			continue
		}
		stack[nw] = w
		nw++
	}
	ret, r2, fret, fret2, capturedErrno := gosyscall.CallNFloatErrno(uintptr(fn), gpr, sse, stack[:nw], errnoFn)
	runtime.KeepAlive(avalue)
	runtime.KeepAlive(rvalue)
	return capturedErrno, i.finishReturn(cif, rvalue, ret, r2, fret, fret2)
}

// executeRegisters is Execute for a call scalarsOnly accepts with at most
// sysvGPRs arguments, so that every one gets a register. The registers go
// in the order Execute gives them otherwise: each class in argument order.
// It is kept apart from executeScalars, whose stack area costs the
// register-only calls a few percent.
func (i *Implementation) executeRegisters(
	cif *types.CallInterface,
	fn unsafe.Pointer,
	rvalue unsafe.Pointer,
	avalue []unsafe.Pointer,
	errnoFn uintptr,
) (cerrno uintptr, err error) {
	var (
		gpr    [sysvGPRs]uintptr
		sse    [sysvSSEs]float64
		ng, ns int
	)
	for idx, t := range cif.ArgTypes {
		if t.Kind == types.FloatType || t.Kind == types.DoubleType {
			*(*uintptr)(unsafe.Pointer(&sse[ns])) = scalarWord(t, avalue[idx])
			ns++
		} else {
			gpr[ng] = scalarWord(t, avalue[idx])
			ng++
		}
	}
	ret, r2, fret, fret2, capturedErrno := gosyscall.CallNFloatErrno(uintptr(fn), gpr, sse, nil, errnoFn)
	runtime.KeepAlive(avalue)
	runtime.KeepAlive(rvalue)
	return capturedErrno, i.finishReturn(cif, rvalue, ret, r2, fret, fret2)
}

func (i *Implementation) Execute(
	cif *types.CallInterface,
	fn unsafe.Pointer,
	rvalue unsafe.Pointer,
	avalue []unsafe.Pointer,
	errnoFn uintptr,
) (cerrno uintptr, err error) {
	if scalarsOnly(cif) {
		if len(cif.ArgTypes) <= sysvGPRs {
			return i.executeRegisters(cif, fn, rvalue, avalue, errnoFn)
		}
		return i.executeScalars(cif, fn, rvalue, avalue, errnoFn)
	}
	// The stack area is sized before any value is placed, so an argument list
	// that does not fit is an error, never a write past the area. A
	// CallInterface filled in by hand reaches this point without the check in
	// PrepareCallInterface.
	// An argument larger than the whole stack area cannot fit, and checking
	// it first keeps the sum in sysvStackBytes from wrapping around.
	for _, argType := range cif.ArgTypes {
		if argType.Size > MaxStackBytes {
			return 0, fmt.Errorf("goffi: a %d-byte argument exceeds the %d bytes of stack the amd64 call path supports",
				argType.Size, MaxStackBytes)
		}
	}
	// Each argument is classified and placed once, here: the placements size
	// the stack area and then say where each value goes.
	var (
		alloc       SysVAllocator
		smallPlaces [smallArgs]sysvPlacement
	)
	places := smallPlaces[:0]
	if len(cif.ArgTypes) > smallArgs {
		places = make([]sysvPlacement, 0, len(cif.ArgTypes))
	}
	// A struct result in memory is returned through caller memory whose
	// address is the hidden first argument in RDI; the callee writes the
	// result there directly.
	sret := sysvRetInMemory(cif)
	if sret {
		alloc.GPR()
	}
	for _, argType := range cif.ArgTypes {
		places = append(places, alloc.place(argType))
	}
	stackBytes := alloc.StackBytes()
	if stackBytes > MaxStackBytes {
		return 0, fmt.Errorf("goffi: arguments need %d bytes of stack, the amd64 call path supports %d",
			stackBytes, MaxStackBytes)
	}
	var (
		gpr   [sysvGPRs]uintptr
		sse   [sysvSSEs]float64
		small [smallStackWords]uintptr
	)
	var stack []uintptr
	if n := int(stackBytes / 8); n > len(small) {
		stack = make([]uintptr, n)
	} else {
		stack = small[:n]
	}
	setSSE := func(reg uint8, bits uintptr) {
		*(*uintptr)(unsafe.Pointer(&sse[reg])) = bits
	}

	if sret {
		gpr[0] = uintptr(rvalue) // RDI, taken first above
	}

	// ffi.CallFunctionContext has checked that avalue holds a value for every
	// argument type.
	for idx, argType := range cif.ArgTypes {
		val := avalue[idx]
		p := &places[idx]

		if argType.Kind == types.StructType {
			if p.onStack {
				sz := argType.Size
				for off := uintptr(0); off < sz; off += 8 {
					stack[int(p.word)+int(off/8)] = loadWord(unsafe.Add(val, off), min(8, sz-off))
				}
				continue
			}
			for k := range int(p.n) {
				off := uintptr(k) * 8
				w := loadWord(unsafe.Add(val, off), min(8, argType.Size-off))
				if p.sse[k] {
					setSSE(p.reg[k], w)
				} else {
					gpr[p.reg[k]] = w
				}
			}
			continue
		}

		w := scalarWord(argType, val)
		switch {
		case p.onStack:
			stack[p.word] = w
		case p.sse[0]:
			setSSE(p.reg[0], w)
		default:
			gpr[p.reg[0]] = w
		}
	}

	// Call via syscall; errnoFn is non-zero on Unix, 0 on Windows.
	// When errnoFn is 0, the assembly skips errno capture (TESTQ/JZ).
	ret, r2, fret, fret2, capturedErrno := gosyscall.CallNFloatErrno(uintptr(fn), gpr, sse, stack, errnoFn)

	runtime.KeepAlive(avalue)
	runtime.KeepAlive(rvalue)

	// If sret, the callee wrote directly into rvalue — no further copy needed.
	if sret {
		return capturedErrno, nil
	}
	return capturedErrno, i.finishReturn(cif, rvalue, ret, r2, fret, fret2)
}

// finishReturn stores the result of a call that did not return it through
// memory into rvalue.
func (i *Implementation) finishReturn(cif *types.CallInterface, rvalue unsafe.Pointer, ret, r2 uintptr, fret, fret2 float64) error {
	retVal := uint64(ret)
	// For float returns, use the float value from XMM0
	if cif.ReturnType.Kind == types.FloatType || cif.ReturnType.Kind == types.DoubleType {
		retVal = *(*uint64)(unsafe.Pointer(&fret))
	}
	return i.handleReturn(cif, rvalue, retVal, uint64(r2), fret, fret2)
}

// scalarWord returns the register or stack word for a non-struct argument.
// Narrow integers are sign- or zero-extended to the full register, as libffi
// does (src/x86/ffi64.c, ffi_call_int). The psABI leaves the upper bits
// unspecified, but clang-built callees rely on the caller extending char and
// short to 32 bits: Apple clang compiles `int64_t f(int8_t a) { return a; }`
// to `movslq %edi, %rax`. A float keeps its exact 32-bit pattern in the low
// bits: widening it to float64 would corrupt what the callee reads.
func scalarWord(t *types.TypeDescriptor, p unsafe.Pointer) uintptr {
	switch t.Kind {
	case types.FloatType:
		return uintptr(math.Float32bits(*(*float32)(p)))
	case types.DoubleType, types.PointerType, types.SInt64Type, types.UInt64Type:
		return *(*uintptr)(p)
	case types.SInt8Type:
		return uintptr(int64(*(*int8)(p)))
	case types.UInt8Type:
		return uintptr(*(*uint8)(p))
	case types.SInt16Type:
		return uintptr(int64(*(*int16)(p)))
	case types.UInt16Type:
		return uintptr(*(*uint16)(p))
	case types.SInt32Type, types.IntType:
		return uintptr(int64(*(*int32)(p)))
	case types.UInt32Type:
		return uintptr(*(*uint32)(p))
	default:
		// For unknown/composite types, pass as pointer-to-value
		return uintptr(p)
	}
}

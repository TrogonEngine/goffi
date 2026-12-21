// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors

//go:build ((linux && !android) || darwin || freebsd || netbsd) && amd64

package ffi

import (
	"runtime"
	"strconv"
	"unsafe"

	archamd64 "github.com/trogonengine/goffi/internal/arch/amd64"
	"github.com/trogonengine/goffi/types"
)

// A word argument comes from one saved register or stack word. On amd64
// the low bytes hold the value and the upper bytes may be unspecified.
type closureWord struct {
	index int
	mask  uintptr
}

// closure is a callback described by a CallInterface (NewClosure).
type closure struct {
	cif          types.CallInterface
	fn           ClosureFunc
	placements   []archamd64.SysVArg
	wordArgs     []closureWord // replaces placements for single-word signatures
	memoryResult bool
	resultSSE    [2]bool
	resultWords  int
}

// NewClosure returns a C function pointer whose arguments and result are
// described by cif, a CallInterface prepared with PrepareCallInterface (or
// PrepareCallInterfaceVariadic), and that calls fn. It is the counterpart of
// libffi's ffi_prep_closure_loc, and of NewCallback for signatures Go types
// can't express: structs filled in by hand, such as packed or over-aligned
// ones, or a signature only known at run time.
//
// The descriptors in cif must not change afterwards. Like NewCallback's, the
// function pointer is valid for the rest of the program, and NewClosure and
// NewCallback share their limit of 2000.
//
// NewClosure is implemented on Unix amd64 and arm64; elsewhere it returns
// ErrClosureUnsupported.
func NewClosure(cif *types.CallInterface, fn ClosureFunc) (uintptr, error) {
	if cif == nil || cif.ReturnType == nil {
		return 0, &InvalidCallInterfaceError{Field: "cif", Reason: "not prepared (use PrepareCallInterface)", Index: -1}
	}
	if fn == nil {
		return 0, &InvalidCallInterfaceError{Field: "fn", Reason: "closure function is nil", Index: -1}
	}
	if cif.Convention != types.UnixCallingConvention {
		return 0, &CallingConventionError{Convention: int(cif.Convention), Platform: runtime.GOOS + "/" + runtime.GOARCH,
			Reason: "closures use the System V convention"}
	}
	for i, t := range cif.ArgTypes {
		if t == nil || t.Kind == types.VoidType {
			return 0, &InvalidCallInterfaceError{Field: "ArgTypes", Reason: "not prepared (use PrepareCallInterface)", Index: i}
		}
	}
	// The signature is immutable for the lifetime of this trampoline.
	c := &closure{cif: *cif, fn: fn}
	var alloc archamd64.SysVAllocator
	if cif.ReturnType.Kind == types.StructType {
		c.resultSSE, c.resultWords, c.memoryResult = archamd64.SysVClasses(cif.ReturnType)
		if c.memoryResult {
			alloc.GPR() // RDI holds the hidden result pointer.
		}
	}
	c.planArgs(&alloc)
	words := int(alloc.StackBytes() / 8)
	if words > callbackMaxStackWords {
		return 0, &InvalidCallInterfaceError{Field: "ArgTypes", Index: -1,
			Reason: "arguments need " + strconv.Itoa(words) + " stack words, at most " +
				strconv.Itoa(callbackMaxStackWords) + " are supported"}
	}

	callbacks.mu.Lock()
	defer callbacks.mu.Unlock()
	if callbacks.count >= maxCallbacks {
		return 0, ErrCallbackLimit
	}
	idx := callbacks.count
	callbacks.entries[idx].Store(&callbackEntry{
		cl: c, stackWords: words,
	})
	callbacks.count++
	return trampolineEntryAddr(idx), nil
}

func (c *closure) planArgs(alloc *archamd64.SysVAllocator) {
	args := c.cif.ArgTypes
	for _, t := range args {
		if t.Size == 0 || t.Size > 8 || t.Alignment > 8 {
			c.placements = make([]archamd64.SysVArg, len(args))
			for i, arg := range args {
				c.placements[i] = alloc.Place(arg)
			}
			return
		}
	}

	c.wordArgs = make([]closureWord, len(args))
	for i, t := range args {
		p := alloc.Place(t)
		index := p.Reg[0]
		switch {
		case p.OnStack:
			index = callbackStackBase + p.Word
		case !p.SSE[0]:
			index += callbackSSERegs
		}
		c.wordArgs[i] = closureWord{index: index, mask: ^uintptr(0) >> (8 * (8 - t.Size))}
	}
}

// closureWrap uses the placements computed by NewClosure. Each invocation
// owns its buffers so concurrent and reentrant calls cannot interfere.
func closureWrap(a *callbackArgs, c *closure, frame []uintptr) {
	rt := c.cif.ReturnType
	var ret unsafe.Pointer
	if c.memoryResult {
		// The function writes the result straight to the caller's buffer.
		sret := frame[callbackSSERegs]
		ret = *(*unsafe.Pointer)(unsafe.Pointer(&sret)) // go.dev/issue/58625
		a.result = sret
	} else {
		ret = alignedBuf(16, 16)
	}

	args := make([]unsafe.Pointer, len(c.cif.ArgTypes))
	if c.wordArgs != nil {
		slots := make([]uintptr, len(args))
		for i, arg := range c.wordArgs {
			slots[i] = frame[arg.index] & arg.mask
			args[i] = unsafe.Pointer(&slots[i])
		}
	} else {
		c.copyAlignedArgs(args, frame)
	}

	c.fn(ret, args)

	if c.memoryResult {
		return
	}
	w := *(*uintptr)(ret)
	switch rt.Kind {
	case types.VoidType:
	case types.FloatType, types.DoubleType:
		a.fresult = w
	case types.StructType:
		setStructResult(a, *(*[2]uintptr)(ret), c.resultSSE, c.resultWords)
	default:
		// Integers and pointers. The ABI leaves the bits above a narrow
		// integer unspecified, but clang relies on them being extended, as
		// libffi's closures do.
		a.result = extendInt(w, rt)
	}
}

func (c *closure) copyAlignedArgs(args []unsafe.Pointer, frame []uintptr) {
	for i, t := range c.cif.ArgTypes {
		p := c.placements[i]
		buf := alignedBuf(t.Size, t.Alignment)
		dst := unsafe.Slice((*byte)(buf), t.Size)
		if p.OnStack {
			copy(dst, unsafe.Slice((*byte)(unsafe.Pointer(&frame[callbackStackBase+p.Word])), t.Size))
		} else {
			var words [2]uintptr
			for k := range p.N {
				if p.SSE[k] {
					words[k] = frame[p.Reg[k]]
				} else {
					words[k] = frame[callbackSSERegs+p.Reg[k]]
				}
			}
			copy(dst, unsafe.Slice((*byte)(unsafe.Pointer(&words[0])), min(t.Size, 16)))
		}
		args[i] = buf
	}
}

# Callback argument support, per platform

`ffi.NewCallback` turns a Go function into a C function pointer. What that
function may look like is narrower than what the calling direction supports,
and it is not the same everywhere. This page says where the limits are and why,
so a caller can tell an unimplemented case from a broken one.

## What is supported today

| | integers, pointers, bool | float32 / float64 | struct by value |
|---|---|---|---|
| linux / darwin / freebsd, **amd64** | yes | yes | **yes** |
| linux / darwin / freebsd, **arm64** | yes | yes | **yes** |
| **android** arm64 (preview, see `docs/ANDROID.md`) | yes | yes | **yes** |
| **windows** (amd64, arm64) | uintptr-sized only | no | no |

Return values follow the same rows: amd64 and arm64 return integers, pointers,
bool, floats and structs (amd64 in RAX and RDX, XMM0 and XMM1, or through the
caller's buffer above 16 bytes; arm64 in X0 and X1, V0–V3 for an HFA, or
through the buffer whose address comes in X8). Windows returns exactly one
uintptr-sized value.

For a signature Go types can't express (a packed or over-aligned struct, or
one only known at run time), `ffi.NewClosure` takes a prepared
`CallInterface` instead of a Go function, as libffi's `ffi_prep_closure_loc`
does. It is implemented on Unix amd64 and arm64 (Android arm64 included) and returns
`ErrClosureUnsupported` elsewhere.

On System V amd64, a packed C struct with a misaligned member, such as
`struct __attribute__((packed)) { char c; int32_t i; }`, needs `NewClosure`.
C passes it on the stack (class MEMORY), but its Go counterpart, such as
`struct{ b [5]byte }`, looks like an ordinary 5-byte struct, so `NewCallback`
reads it from registers and gets the wrong bytes (#143). `NewClosure` places
it from its descriptor, as calls do once #130 is in.

A returned pointer (`*T` or `unsafe.Pointer`) must not refer to Go memory that
C keeps after the callback returns, unless the memory is pinned
(`runtime.Pinner`) for as long as C uses it: the garbage collector does not see
C's copy. goffi cannot check this (cgo checks the pointer's value at run time;
goffi has only the type), so returning C memory or a `runtime/cgo.Handle` is
the safe default. Struct arguments may hold strings, whose header matches C
`{pointer, length}` shapes such as `WGPUStringView`, and slices, whose header is
three words, `{pointer, length, capacity}`. `NewCallback` panics on an
interface, map, chan or func field, which C cannot produce (a C function
pointer belongs in a `uintptr` or `unsafe.Pointer` field), and on a
`complex64` or `complex128` field, which C passes in SSE registers that the
dispatcher does not read for struct fields.

A packed C struct (`#pragma pack`, `__attribute__((packed))`) with a member
off its natural alignment cannot be a by-value callback argument. C passes it
in memory, while the dispatcher classifies the Go struct you write for it
(such as `struct{ b [5]byte }` for a packed `{char; int32_t}`) by its fields
and reads registers, so that argument and every later one arrive wrong.
`NewCallback` cannot tell the two apart from the Go type. Take such a struct
by pointer.

Windows is not a gap to close. `ffi.NewCallback` there delegates to Go's
`syscall.NewCallback`, which accepts only uintptr-sized arguments and one
uintptr-sized result; that is the whole contract the platform offers without
cgo, and `purego` documents the same one.

## How arm64 decodes structs

A signature with a struct argument or result is decoded from descriptors of
its Go types (`descriptorOf`, `ffi/closure_arm64.go`) with the call path's own
AAPCS64 placement (`internal/arch/arm64/layout.go`, `ArgPlacer`), the decoder
`NewClosure` uses too. So calls and callbacks place arguments by one set of
rules, Apple's stack packing included:

- **HFA** (one to four floats or doubles, arrays and nested structs
  included): one V register per element, read from its low 4 or 8 bytes.
- **Other structs of up to 16 bytes:** one or two X registers.
- **Larger structs:** a pointer to the caller's copy, in an X register or on
  the stack.
- **Too few registers left:** the whole struct goes on the stack, and later
  arguments of that class do too.
- **Results:** an HFA in V0–V3, up to 16 bytes in X0 and X1, larger through
  the buffer whose address the caller passes in X8.

Signatures without a struct keep the direct register decoding.

## On Windows

Take a pointer instead of a value. `func(r *Rect)` is one register on every
platform in the table, costs nothing, and is what most C APIs that hand a
struct to a callback do anyway.

# Platform Support

goffi's contract is a **zero-CGO** build: everything below is what you get with
`CGO_ENABLED=0`. `CGO_ENABLED=1` works too and shares the same ABI fast paths,
but no target in this table *requires* it.

`scripts/check-platforms.sh` owns this table. CI runs it on every push, so a row
here that disagrees with reality breaks the build.

## Tiers

| Tier      | `LoadLibrary` / `GetSymbol` | `CallFunction` | `NewCallback` |
| --------- | --------------------------- | -------------- | ------------- |
| `full`    | yes                         | yes            | yes           |
| `nocb`    | yes                         | yes            | fails explicitly |
| `load`    | yes                         | `ErrUnsupportedArchitecture` | yes (via `syscall.NewCallback`) |
| `pending` | not supported               | —              | —             |

## Matrix

| Platform | Arch    | Tier      | ABI              | Since  | CI                     |
| -------- | ------- | --------- | ---------------- | ------ | ---------------------- |
| Linux    | amd64   | `full`    | System V         | v0.1.0 | Runtime tested         |
| Linux    | arm64   | `full`    | AAPCS64          | v0.3.0 | Runtime tested         |
| macOS    | amd64   | `full`    | System V         | v0.1.1 | Runtime tested         |
| macOS    | arm64   | `full`    | AAPCS64          | v0.3.7 | Runtime tested (M-series) |
| Windows  | amd64   | `full`    | Win64            | v0.1.0 | Runtime tested         |
| Windows  | arm64   | `full`    | AAPCS64          | v0.5.0 | Runtime tested         |
| FreeBSD  | amd64   | `full`    | System V         | v0.5.0 | Runtime tested (VM)    |
| FreeBSD  | arm64   | `full`    | AAPCS64          | v0.5.3 | Runtime tested (VM, QEMU) |
| NetBSD   | amd64   | `full`    | System V         | unreleased | Runtime tested (VM) |
| NetBSD   | arm64   | `full`    | AAPCS64          | unreleased | Runtime tested (VM, QEMU) |
| Android  | arm64   | `full`    | AAPCS64 (Bionic) | v0.6.1 | Preview (API 29+); tests on an emulator, arm64 translated |
| Windows  | 386     | `load`    | —                | —      | Build verified (loader only) |
| Linux    | 386     | `pending` | cdecl            | —      | Tracked as pending     |
| Linux    | arm     | `pending` | AAPCS32          | —      | Tracked as pending     |
| Linux    | loong64 | `pending` | LP64D            | —      | Tracked as pending     |
| Linux    | ppc64le | `pending` | ELFv2            | —      | Tracked as pending     |
| Linux    | riscv64 | `pending` | LP64D            | —      | Tracked as pending     |
| Linux    | s390x   | `pending` | z/Architecture   | —      | Tracked as pending     |

### Build flags

No target needs extra build flags. A plain `CGO_ENABLED=0 go build` works on
FreeBSD too.

On FreeBSD `internal/fakecgo` defines `environ` and `__progname`. They have to
reach the **dynamic** symbol table, not just the static one: crt1 normally
defines them, and `libc.so.7` carries undefined references that rtld resolves
against the main program. Go's `runtime/cgo` exports them with
`//go:cgo_export_dynamic`, a pragma the compiler only accepts in cgo-generated
code and in "std" packages, so goffi used to need
`-gcflags=github.com/trogonengine/goffi/internal/fakecgo=-std`. Now a small host
object (`internal/fakecgo/environ_freebsd_{amd64,arm64}.syso`, built from
`internal/fakecgo/environ/`) loads both addresses through the GOT, and the Go
linker gives a symbol with a GOT entry a dynamic symbol. The platform-matrix
CI job checks both symbols in a FreeBSD binary's dynamic symbol table, and the
FreeBSD VM jobs run the suite without the flag.

NetBSD needs no flag: its shim keeps the `//go:linkname` definitions only, the
same as Go's own `runtime/cgo` and purego, and the NetBSD VM job proves the
process starts and the whole suite passes there.

## ABI conformance

What each platform's calls are checked against, which C features goffi supports, and its limits: [ABI_CONFORMANCE.md](ABI_CONFORMANCE.md).

## Comparison with purego

purego is the reference for breadth, so the table below is the honest diff.
Rows marked *(cgo)* are `CGO_ENABLED=1`-only in purego and therefore out of
scope for goffi by design.

| Target            | purego | goffi     |
| ----------------- | ------ | --------- |
| linux/amd64       | Tier 1 | `full`    |
| linux/arm64       | Tier 1 | `full`    |
| darwin/amd64      | Tier 1 | `full`    |
| darwin/arm64      | Tier 1 | `full`    |
| windows/amd64     | Tier 1 | `full`    |
| windows/arm64     | Tier 1 | `full`    |
| freebsd/amd64     | Tier 2 | `full`    |
| freebsd/arm64     | Tier 2 | `full`    |
| netbsd/amd64      | Tier 2 | `full`    |
| netbsd/arm64      | Tier 2 | `full`    |
| windows/386       | Tier 2 (SyscallN + NewCallback only) | `load` (same shape) |
| android/arm64     | Tier 1 *(cgo)* | `full`, and without cgo |
| linux/386         | Tier 2 | `pending` |
| linux/arm         | Tier 2 | `pending` |
| linux/loong64     | Tier 2 | `pending` |
| linux/ppc64le     | Tier 2 | `pending` |
| linux/riscv64     | Tier 2 | `pending` |
| linux/s390x       | Tier 2 (needs cgo before Go 1.27) | `pending` |
| ios/amd64, ios/arm64 | Tier 1 *(cgo)* | out of scope |
| android/amd64, android/386, android/arm | *(cgo)* | out of scope |
| windows/arm       | Tier 2, dropped by Go 1.26 | out of scope |

## What "pending" costs

Each pending architecture needs roughly the same six pieces. This is why they
are tracked rather than stubbed: an FFI backend that compiles but gets register
assignment subtly wrong is worse than a clean `ErrUnsupportedArchitecture`.

1. `internal/syscall/syscall_<arch>.s` — the call trampoline that loads
   integer/float registers from the argument block, spills the rest to the
   outgoing stack area, calls the target, and writes the return registers back.
2. `internal/syscall/errno_stubs_<arch>.s` — in-trampoline errno capture, taken
   immediately after the C call returns while still on the same OS thread.
3. `internal/arch/<arch>/` — argument classification for that ABI plus the
   `Execute` that maps a `CallInterface` onto the register file.
4. `internal/fakecgo/asm_<arch>.s` + `trampolines_<arch>.s` + `abi_<arch>.h` —
   `crosscall2`, `threadentry`, `setg`, and the C↔Go ABI shims, without which
   `CGO_ENABLED=0` cannot start at all.
5. `internal/dl/dl_stubs_<arch>.s` + `dl_wrappers_<arch>.s` — the dlopen/dlsym
   bridge.
6. Callback trampolines, or an explicit `NewCallback` failure (the `nocb`
   tier).

Notes per architecture:

- **386** — cdecl passes everything on the stack, which makes the trampoline the
  simplest of the six, but 64-bit arguments must be split across two slots and
  float returns come back on the x87 stack (`ST(0)`), not in a register.
- **arm** — AAPCS32; armhf passes floats in VFP registers while Go's `linux/arm`
  has its own GOARM levels, so the soft-float/hard-float split has to be handled
  explicitly.
- **loong64**, **riscv64** — LP64D, closest in shape to AAPCS64; likely the
  cheapest two to land after the framework exists.
- **ppc64le** — ELFv2, with the TOC/r12 entry conventions and a separate
  stack-argument area.
- **s390x** — big-endian, so sub-8-byte integers are right-justified in their
  register slot while float32 is left-justified. Also needs Go 1.27 for a
  cgo-free build, matching purego.

See [ROADMAP.md](../ROADMAP.md) for sequencing.

# Android arm64 preview candidate

goffi carries an Android arm64/API 29+ preview candidate. Cross-build, ABI,
and ELF probes pass, and CI runs the `ffi` test suite, callbacks included, on
an Android emulator in both cgo modes (see [Testing on Android](#testing-on-android)).
Physical-device validation is still required before this can be described as
released Android support.

The implementation follows the pinned Go runtime's Android AAPCS64 startup
contract. The four-argument `_cgo_init` entry point and TLS setup are
irreducible: the runtime passes `(g, setg_gcc, &runtime.tls_g, TLS base)` before
ordinary `runtime.cgocall` is available, then reads the Go `g` pointer from
Bionic's `TLS_SLOT_APP` (slot 2). The fakecgo trampoline must preserve all four
registers, validate API/TLS first, and use Bionic's LP64 pthread and signal
layouts; a generic Linux startup path would corrupt runtime state before Go
could report an error.

Both build modes are candidate build surfaces:

```sh
# No C compiler is needed for this mode.
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build ./...

# For applications that already use cgo, point CC at the API-29 NDK driver.
CC="$ANDROID_NDK_HOME/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android29-clang" \
GOOS=android GOARCH=arm64 CGO_ENABLED=1 go build ./...
```

The cgo=0 path uses direct Bionic `libc.so`/`libdl.so` dynamic imports and the
fakecgo startup path. The cgo=1 path uses small NDK C wrappers so external
linking never emits an AAPCS64 branch relocation to a `cgo_import_dynamic`
symbol. Both paths reject glibc sonames and `__errno_location`.

`runtime.iscgo` is intentionally true in the cgo=0 path. Android builds also
satisfy Go's `linux` build term, so the shared `iscgo.go`, `callbacks.go`, and
`setenv.go` wiring is selected. `runtime.cgocall` rejects ordinary Unix targets
when `iscgo` is false; when it is true, the runtime also selects its cgo-aware
thread, TLS, signal, traceback, and extra-M paths. Android fakecgo supplies the
init, thread-start, environment, pthread-key, and bind hooks those paths expect.
## Callbacks

`ffi.NewCallback` and `ffi.NewClosure` work on Android arm64 in both cgo modes
and take the linux/arm64 path unchanged: the same AAPCS64 trampoline table
(`ffi/callback_arm64.s`), dispatcher and argument decoding. The dispatcher
enters Go through `crosscall2` and `runtime.cgocallback`, from runtime/cgo with
cgo=1 and from fakecgo with cgo=0.

A callback on a thread Go created finds its `g` in `TLS_SLOT_APP`. A callback
on a thread C created (a driver's worker, `pthread_create`) finds no `g` there,
and the runtime adopts the thread as an extra M (`needm`): it takes an M from
the extra list, stores the new `g` in `TLS_SLOT_APP` through `setg_gcc`,
estimates the thread's stack bounds around the current stack pointer (fakecgo
supplies no `_cgo_getstackbound`, as on Linux), and keeps the signal stack
Bionic gave the thread (every Bionic pthread has an alternate signal stack;
the runtime uses it as `gsignal`'s stack, as it does on glibc). fakecgo
creates no pthread key (`_cgo_pthread_key_created` stays 0), so the M is
returned after each callback (`dropm`) rather than bound to the thread until
it exits; that is the Linux fakecgo behaviour as well.

The Android-specific pieces are the ones startup already uses: the
four-argument `_cgo_init`, the slot-2 TLS check, and Bionic's pthread, signal
and mutex layouts. Callbacks add no new fakecgo entry point.

Dynamic-library handles are retained for process lifetime. `RTLD_NOW | RTLD_LOCAL
| RTLD_NODELETE` makes that policy explicit, and `FreeLibrary` is safe to call
but does not unload code that may still have function pointers in use.

## Testing on Android

`scripts/test-android-device.sh DIR` pushes the test binaries in `DIR` to a
device or emulator with adb, runs each one and fails when one fails. Build
them, and the C test library the struct and callback tests load, with the
NDK (cgo=1 shown; for cgo=0 drop `CC` and add the `./internal/fakecgo` test
binary):

```sh
cc="$ANDROID_NDK_HOME/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android29-clang"
mkdir -p android-tests
GOOS=android GOARCH=arm64 CGO_ENABLED=1 CC="$cc" go test -c -o android-tests/ffi.test ./ffi
"$cc" -shared -fPIC -O2 -pthread -o android-tests/libstructtest.so ffi/testdata/structtest.c
scripts/test-android-device.sh android-tests -test.v
```

On the device the binary has no C compiler, so it loads the library named in
`GOFFI_STRUCTTEST_LIB` (the script sets it); without it the C-backed tests
skip. The callback tests include callbacks from threads C creates
(`TestCallback_FromCThread`), sixteen such threads at once under GC
(`TestCallbackStress_*`), goroutine stack growth inside a callback
(`TestCallbackGrowStack`, `TestCallbackFastPath_ReentrantGrowStack`) and
callbacks from a `CallBatch` (`TestCallBatchCallback`).

The `android-emulator` CI job runs this in both cgo modes on an x86_64
Android 14 (API 34) emulator image. GitHub's arm64 runners have no KVM and
Google ships no emulator for Linux arm64 hosts, so arm64 images cannot run
accelerated; the x86_64 image runs arm64 executables through its ARM
translation layer (`libndk_translation`) with its own arm64 Bionic. That
exercises Bionic's loader, TLS, pthreads and signal delivery, and goffi's
arm64 code, but on a translated CPU: it is not evidence about real arm64
cores (memory ordering, pointer authentication, vendor kernels and drivers).

No Go program starts under that translation layer with a stock toolchain,
with or without goffi. The translator hands the process a vDSO without
version definitions, and the Go runtime's `vdsoFindVersion` dereferences the
missing table (SIGSEGV at address 0x2 before `main`); Go 1.26 also reads
`CNTFRQ_EL0` in `procyield`, which the translator does not implement
(SIGILL). The job therefore builds with Go 1.25.12 and one runtime line
changed, so that `vdsoFindVersion` returns 0 for such a vDSO, as glibc does.
On a device, or an arm64 emulator image, the stock toolchain is the one to
use.

## Regression probe

The NDK header, Go layout, cgo=0/cgo=1 cross-build, and ELF dependency checks
are reproducible without a device:

```sh
ANDROID_NDK_HOME=/path/to/android-ndk-r29 scripts/check-android-arm64.sh
```

The audited source/ABI matrix is Go 1.25.12 and Go 1.26.5 with Android NDK
r29 (`29.0.14206865`). Keep both Go lines in CI when runtime startup files or
TLS offsets change upstream. Passing this probe is not physical-device
startup evidence.

In CI the probe runs on every pull request (`Android arm64 (Go …)` jobs), and
so do the emulator tests (`Android arm64 emulator (cgo=…)` jobs), but while
Android is a preview they are informational: a failure shows on the PR and
does not block `CI Success` or merging. Once physical-device validation
exists, the jobs go back into the required set.

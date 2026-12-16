//go:build (linux || darwin || freebsd || netbsd) && arm64

package ffi

import gosyscall "github.com/trogonengine/goffi/internal/syscall"

// replayBatch calls the replay routine with calls and n in R0 and R1, through
// the same AAPCS64 path as every other call (runtime.cgocall).
func replayBatch(calls, n uintptr) {
	gosyscall.CallNFloat(batchReplayPC, [8]uintptr{calls, n}, [8]uint64{}, nil, 0)
}

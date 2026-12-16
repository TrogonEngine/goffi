//go:build (linux || darwin || freebsd || netbsd) && amd64 && !android

package ffi

import gosyscall "github.com/trogonengine/goffi/internal/syscall"

// replayBatch calls the replay routine with calls and n in DI and SI, through
// the same System V path as every other call (runtime.cgocall).
func replayBatch(calls, n uintptr) {
	gosyscall.CallNFloat(batchReplayPC, [6]uintptr{calls, n}, [8]float64{}, nil)
}

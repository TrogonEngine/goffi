//go:build windows && (amd64 || arm64)

package ffi

import "syscall"

// replayBatch calls the replay routine with calls and n as its first two
// arguments, through syscall.SyscallN as every other Windows call.
func replayBatch(calls, n uintptr) {
	syscall.SyscallN(batchReplayPC, calls, n)
}

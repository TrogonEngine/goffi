//go:build !((linux || darwin || freebsd || netbsd || windows) && (amd64 || arm64) && !(android && amd64))

package ffi

// batchReplaySupported: there is no replay routine for this platform, so
// CallBatch calls the functions one at a time.
const batchReplaySupported = false

func replayBatch(calls, n uintptr) { panic("ffi: no batch replay routine on this platform") }

//go:build (linux || darwin || freebsd || netbsd || windows) && (amd64 || arm64) && !(android && amd64)

package ffi

// batchReplaySupported: CallBatch runs a batch with one call into the replay
// routine of the platform's C calling convention (batch_replay_amd64.s,
// batch_replay_windows_amd64.s, batch_replay_arm64.s).
const batchReplaySupported = true

// batchReplayPC is the address of the replay routine, filled in by the
// assembler.
var batchReplayPC uintptr

// The test probe (batchProbe in the same files) and what it records.
var (
	batchProbePC       uintptr
	batchProbeOut      [4][8]uint64
	batchProbeStack    [4][8]uint64 // arm64: the first eight stack slots
	batchProbeCalls    uint64
	batchProbeMisalign uint64
)

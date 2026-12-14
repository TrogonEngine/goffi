//go:build (linux || darwin || freebsd || netbsd || windows) && (amd64 || arm64) && !(android && amd64)

package ffi

import "runtime"

// appleVariadicStack: the platform's convention passes variadic arguments
// on the stack (Apple arm64), so the replay copies them there.
var appleVariadicStack = runtime.GOARCH == "arm64" && (runtime.GOOS == "darwin" || runtime.GOOS == "ios")

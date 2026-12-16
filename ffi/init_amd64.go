//go:build amd64 && (linux || darwin || freebsd || netbsd || windows) && !(android && amd64)

package ffi

import _ "github.com/trogonengine/goffi/internal/arch/amd64"

#!/bin/sh
# SPDX-License-Identifier: MIT
# SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors

# All of goffi's macOS tests for the Go on PATH, in one CI job, since macOS
# runners are scarce. Every step runs even if an earlier one fails; the failed
# ones are listed at the end.
#
#   scripts/test-macos.sh minimum   the go.mod minimum: also coverage, the
#                                   unoptimized fakecgo run and goffi_static
#   scripts/test-macos.sh stable    the current stable Go
set -u
cd "$(dirname "$0")/.."

mode=${1:-}
case "$mode" in
minimum | stable) ;;
*)
	echo "usage: scripts/test-macos.sh minimum|stable" >&2
	exit 2
	;;
esac

failed=""
step() {
	name=$1
	shift
	echo "=> $name"
	"$@" || failed="$failed
   $name"
}

go version
for cgo in 0 1; do
	export CGO_ENABLED=$cgo
	step "cgo=$cgo: go test ./..." go test -count=1 ./...
	if [ "$mode" = minimum ]; then
		mkdir -p "coverage-cgo$cgo"
		step "cgo=$cgo: coverage" go test -coverprofile="coverage-cgo$cgo/coverage.txt" -covermode=atomic ./ffi ./types
		step "cgo=$cgo: -tags goffi_static" go test -count=1 -tags goffi_static ./...
	fi
done

if [ "$mode" = minimum ]; then
	# How debuggers build; see the same step in the test job.
	step "cgo=0: fakecgo unoptimized" env CGO_ENABLED=0 go test -count=1 "-gcflags=all=-N -l" ./internal/fakecgo
fi
step "cgo=1: -race" env CGO_ENABLED=1 go test -race -count=1 ./...
for link in external internal; do
	step "cgo=1: -linkmode=$link" env CGO_ENABLED=1 go test -count=1 -ldflags=-linkmode=$link ./...
done
unset CGO_ENABLED
step "linktest" sh scripts/run-linktest.sh

if [ -n "$failed" ]; then
	echo "FAIL:$failed"
	exit 1
fi
echo "PASS"

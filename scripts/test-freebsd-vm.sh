#!/bin/sh
# SPDX-License-Identifier: MIT
# SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors
#
# test-freebsd-vm.sh — run goffi's test suite on a real FreeBSD system.
#
# CI runs this inside a FreeBSD VM (vmactions/freebsd-vm, see the
# test-freebsd job in .github/workflows/ci.yml). Cross-compiling for FreeBSD
# proves the code builds; only running it proves the call path, callbacks and
# internal/fakecgo work against FreeBSD's libc, libthr and kernel.
#
# Requires Go in /usr/local/go and the base system C compiler (cc).

set -eu

PATH=/usr/local/go/bin:$PATH
export PATH

# The C-backed end-to-end tests build ffi/testdata/structtest.c with $CC
# (default gcc, which FreeBSD's base system does not ship). Use the system
# compiler and fail, instead of skipping, if the library cannot be built.
CC=cc
GOFFI_REQUIRE_TESTLIB=1
export CC GOFFI_REQUIRE_TESTLIB

echo "=> system"
uname -a
go version
cc --version
go env GOOS GOARCH CC

# Run both modes even when the first one fails, so one CI run shows both;
# the script fails at the end if either did.
failed=""

# With CGO_ENABLED=0, internal/fakecgo must be compiled as a std package so
# that its //go:cgo_export_dynamic directives are accepted on FreeBSD.
echo "=> go test CGO_ENABLED=0"
CGO_ENABLED=0 go test -count=1 -v \
	-gcflags=github.com/go-webgpu/goffi/internal/fakecgo=-std ./... ||
	failed="$failed CGO_ENABLED=0"

echo "=> go test CGO_ENABLED=1"
CGO_ENABLED=1 go test -count=1 -v ./... ||
	failed="$failed CGO_ENABLED=1"

# With cgo on, goffi loads libraries through cgo (internal/dl/dl_cgo.go), so
# it links externally too (#72); -tags goffi_dynimport keeps the
# dynamic-import stubs, which link only internally.
# On arm64 the cgo loader is opt-in (-tags goffi_cgo_dl): Go links
# freebsd/arm64 externally with -fuse-ld=bfd, which needs binutils.
cgodl=""
if [ "$(go env GOARCH)" = arm64 ]; then
	cgodl="-tags=goffi_cgo_dl"
fi
echo "=> go test CGO_ENABLED=1 -linkmode=external $cgodl"
CGO_ENABLED=1 go test -count=1 $cgodl -ldflags=-linkmode=external ./ffi/ ||
	failed="$failed external-link"
echo "=> go test CGO_ENABLED=1 -tags goffi_dynimport"
CGO_ENABLED=1 go test -count=1 -tags goffi_dynimport ./ffi/ ||
	failed="$failed goffi_dynimport"
echo "=> link test: goffi next to purego and a cgo package (#72)"
LINKTEST_BRIDGE=${cgodl#-tags=} sh scripts/run-linktest.sh ||
	failed="$failed linktest"

# The race detector needs cgo; -race also enables checkptr (see the race
# step in ci.yml). Go supports it on freebsd/amd64 only.
race=""
if [ "$(go env GOARCH)" = amd64 ]; then
	echo "=> go test -race CGO_ENABLED=1"
	CGO_ENABLED=1 go test -race -count=1 ./... ||
		failed="$failed -race"
	race=" and -race"
fi

if [ -n "$failed" ]; then
	echo "FAIL:$failed"
	exit 1
fi
echo "PASS: CGO_ENABLED=0, CGO_ENABLED=1, external link, goffi_dynimport, link test$race"

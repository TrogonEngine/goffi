#!/usr/bin/env bash
set -euo pipefail

# Build goffi for iOS and run its ffi tests on the iOS simulator.
#
# Go links every iOS program with Apple's toolchain, and it reaches that
# toolchain only through cgo: `CGO_ENABLED=0 GOOS=ios` fails in the Go linker
# ("requires external (cgo) linking") before goffi is involved. So iOS is a
# cgo-only target. goffi's own code is the darwin code; only the final link
# differs from macOS.
#
# Needs macOS with Xcode and an iOS simulator runtime. Usage:
#   scripts/check-ios.sh            # device build + simulator build and tests
#   scripts/check-ios.sh device     # device build only
#   scripts/check-ios.sh simulator  # simulator build and tests only

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
MIN_IOS=${GOFFI_IOS_MIN:-15.0}
WHAT=${1:-all}

[[ "$(uname -s)" == Darwin ]] || { echo "check-ios.sh needs macOS with Xcode" >&2; exit 2; }
command -v xcrun >/dev/null || { echo "xcrun not found: install Xcode" >&2; exit 2; }

WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

# clang_wrapper SDK TARGET writes a C compiler wrapper for one SDK and target
# triple, the way Go's misc/ios/clangwrap.sh does.
clang_wrapper() {
	local sdk=$1 target=$2 out="$WORK/clang-$1"
	local clang sysroot
	clang=$(xcrun --sdk "$sdk" --find clang)
	sysroot=$(xcrun --sdk "$sdk" --show-sdk-path)
	cat >"$out" <<EOF
#!/bin/sh
exec "$clang" -target "$target" -isysroot "$sysroot" "\$@"
EOF
	chmod +x "$out"
	echo "$out"
}

# check_platform BINARY WANT: the Mach-O LC_BUILD_VERSION platform must be
# WANT (2 = iOS, 7 = iOS simulator), or the binary was linked for the wrong
# SDK even though it built.
check_platform() {
	local got
	got=$(otool -l "$1" | awk '/LC_BUILD_VERSION/{f=1} f && $1=="platform"{print $2; exit}')
	if [[ "$got" != "$2" ]]; then
		echo "$1: LC_BUILD_VERSION platform is '$got', want $2" >&2
		exit 1
	fi
	echo "$1: platform $got, $(lipo -archs "$1")"
}

build_for() {
	local sdk=$1 target=$2 platform=$3 out=$4
	echo "== iOS $sdk ($target)"
	(
		cd "$ROOT"
		export GOOS=ios GOARCH=arm64 CGO_ENABLED=1 CC
		CC=$(clang_wrapper "$sdk" "$target")
		go build ./types ./ffi
		# -unsafeptr=false: ffi/dl_darwin.go turns the handles dlopen and dlsym
		# return (C memory, never Go memory) into unsafe.Pointer on purpose.
		go vet -unsafeptr=false ./types ./ffi
		(cd examples/simple && go build -o "$WORK/simple-$sdk" .) # its own module
		go test -c -o "$out" ./ffi
	)
	check_platform "$WORK/simple-$sdk" "$platform"
	check_platform "$out" "$platform"
}

# boot_simulator prints the UDID of a booted iPhone simulator, booting the
# first available one when none is.
boot_simulator() {
	local udid
	udid=$(xcrun simctl list devices booted -j |
		python3 -c 'import json,sys; d=json.load(sys.stdin)["devices"]; print(next((x["udid"] for v in d.values() for x in v if x["name"].startswith("iPhone")), ""))')
	if [[ -z "$udid" ]]; then
		udid=$(xcrun simctl list devices available -j |
			python3 -c 'import json,sys; d=json.load(sys.stdin)["devices"]; print(next((x["udid"] for k,v in d.items() if "iOS" in k for x in v if x["name"].startswith("iPhone")), ""))')
		[[ -n "$udid" ]] || { echo "no available iPhone simulator" >&2; exit 1; }
		xcrun simctl boot "$udid" >&2
	fi
	xcrun simctl bootstatus "$udid" -b >&2
	echo "$udid"
}

if [[ "$WHAT" == all || "$WHAT" == device ]]; then
	build_for iphoneos "arm64-apple-ios$MIN_IOS" 2 "$WORK/ffi-device.test"
fi

if [[ "$WHAT" == all || "$WHAT" == simulator ]]; then
	build_for iphonesimulator "arm64-apple-ios$MIN_IOS-simulator" 7 "$WORK/ffi-sim.test"
	udid=$(boot_simulator)
	echo "== ffi tests on simulator $udid"
	# simctl spawn runs a command-line binary inside the simulator; it
	# passes SIMCTL_CHILD_* variables to the child without the prefix.
	set +e
	SIMCTL_CHILD_CI="${CI:-}" xcrun simctl spawn "$udid" "$WORK/ffi-sim.test" -test.count=1 -test.v 2>&1 | tee "$WORK/sim.log"
	status=${PIPESTATUS[0]}
	set -e
	grep -E '^ *--- FAIL' "$WORK/sim.log" || true
	grep -oE '^--- (PASS|FAIL|SKIP)' "$WORK/sim.log" | sort | uniq -c || true
	if [[ $status -ne 0 ]] || ! grep -qx PASS "$WORK/sim.log"; then
		echo "ffi tests failed on the iOS simulator (exit $status)" >&2
		exit 1
	fi
fi

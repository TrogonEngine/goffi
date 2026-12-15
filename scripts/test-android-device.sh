#!/usr/bin/env bash
set -euo pipefail

# Run goffi's Android arm64 test binaries on a device or emulator over adb.
#
#   scripts/test-android-device.sh DIR [test flags...]
#
# DIR holds test binaries built with `go test -c` for GOOS=android
# GOARCH=arm64 (one *.test file per package) and, optionally,
# libstructtest.so, ffi/testdata/structtest.c built with the NDK's
# aarch64-linux-android29-clang. With the library present the C-backed tests
# (struct, callback float ABI, callbacks from C threads) run instead of
# skipping: a test binary on the device has no C compiler to build it.
#
# Each binary runs in its own directory under /data/local/tmp. The script
# fails when any binary fails, and also when adb loses the exit status.
# Extra arguments go to every test binary (default: -test.v).

dir=${1:?usage: $0 DIR [test flags...]}
shift
flags=("$@")
[[ ${#flags[@]} -gt 0 ]] || flags=(-test.v)

adb=${ADB:-adb}
remote=/data/local/tmp/goffi-test

shopt -s nullglob
tests=("$dir"/*.test)
[[ ${#tests[@]} -gt 0 ]] || { echo "no *.test binaries in $dir" >&2; exit 2; }

# A device that has just booted can be too short of memory to start a shell
# ("fork failed: Out of memory"). Only the setup commands go through here: they
# are safe to repeat, and a test binary must never get a second chance.
setup() {
	local try
	for try in 1 2 3 4 5; do
		"$adb" shell "$@" && return 0
		echo "adb shell $* failed (try $try of 5)" >&2
		sleep 5
	done
	return 1
}

"$adb" wait-for-device
echo "device: $("$adb" shell getprop ro.product.model | tr -d '\r')," \
	"API $("$adb" shell getprop ro.build.version.sdk | tr -d '\r')," \
	"ABIs $("$adb" shell getprop ro.product.cpu.abilist | tr -d '\r')," \
	"native bridge $("$adb" shell getprop ro.dalvik.vm.native.bridge | tr -d '\r')"

setup rm -rf "$remote"
setup mkdir -p "$remote"
env=()
if [[ -f "$dir/libstructtest.so" ]]; then
	"$adb" push "$dir/libstructtest.so" "$remote/libstructtest.so" >/dev/null
	env=(GOFFI_STRUCTTEST_LIB="$remote/libstructtest.so")
fi

failed=0
for t in "${tests[@]}"; do
	name=$(basename "$t")
	"$adb" push "$t" "$remote/$name" >/dev/null
	setup chmod 755 "$remote/$name"
	echo "=== $name ${flags[*]}"
	# adb shell returns the remote status only with the shell v2 protocol;
	# print it as well, so an old adb or a dropped connection cannot pass.
	log=$(mktemp)
	"$adb" shell "cd $remote && ${env[*]} ./$name ${flags[*]}; echo goffi-test-exit=\$?" 2>&1 |
		tr -d '\r' | tee "$log" || true
	status=$(sed -n 's/^goffi-test-exit=\([0-9]*\)$/\1/p' "$log" | tail -n1)
	rm -f "$log"
	if [[ "$status" != 0 ]]; then
		echo "::error::$name failed on Android (exit ${status:-unknown})"
		failed=1
	fi
done
exit "$failed"

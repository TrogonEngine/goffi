#!/bin/sh
# SPDX-License-Identifier: MIT
# SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors
#
# Rebuilds ../environ_freebsd_{amd64,arm64}.syso from the .S files here.
# Needs clang (any version that targets amd64 and arm64). The objects hold
# no debug information, so the bytes depend only on the assembly.

set -eu
cd "$(dirname "$0")"
clang --target=x86_64-unknown-freebsd -g0 -c environ_amd64.S -o ../environ_freebsd_amd64.syso
clang --target=aarch64-unknown-freebsd -g0 -c environ_arm64.S -o ../environ_freebsd_arm64.syso

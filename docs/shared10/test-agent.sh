#!/bin/bash
# SPDX-License-Identifier: GPL-2.0-or-later
# Run inside a disposable Linux copy with cached modules and only loopback.
# Test this tree, including its local edits. Never switch back to HEAD.
set -euo pipefail
umask 022
cd "$(dirname "$0")/../.."
[[ $(uname -s) == Linux && $EUID -ne 0 ]] || { echo 'Run as a non-root Linux user.' >&2; exit 1; }
[[ $(ip -o link show | awk -F': ' '{print $2}' ) == lo ]] || { echo 'Use a loopback-only test namespace.' >&2; exit 1; }
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off
unset UOW_FT_NETTEST INFORM_INTEROP_IN INFORM_INTEROP_OUT GUEST_NFT_OUT
git rev-parse HEAD
go version
sh tools/check.sh
go test -race -count=1 ./...
go test -count=1 -v -run '^Test(Shared10.*|SharedWiphyScan|SixGHz.*|NeighborOwnership|AdoptedOpenWrtTelemetry)$' \
    ./cmd/uow ./internal/device ./internal/openwrt
bin=dist/openwrt/bin/uow-aarch64
go version -m "$bin" | grep -E 'GOOS=|GOARCH=|CGO_ENABLED=|vcs\.'
wc -c "$bin"
sha256sum "$bin"

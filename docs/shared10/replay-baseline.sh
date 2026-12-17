#!/bin/bash
# SPDX-License-Identifier: GPL-2.0-or-later
# Offline. Only the disposable clone receives test inputs, patches and builds.
set -euo pipefail
umask 077
here=$(cd "$(dirname "$0")" && pwd -P)
src=${1:-"$here/../.."}
pin=$(git -C "$src" rev-parse HEAD)
main=49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb
case "$pin" in
  "$main"|1c614f2604ad3693ed7e50c8259d081543adf6fc)
    project=unifi-openwrt-sbe1v1k; out=dist/openwrt/bin/uow-aarch64 ;;
  4fb0f81612960fabe3c1c38db74e9fca44208b28)
    project=unifi-wrt; out=dist/unifi-wrt-linux-arm64 ;;
  *) echo 'Unsupported source pin' >&2; exit 2 ;;
esac
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOWORK=off
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git clone -qn --local --no-hardlinks "$src" "$tmp/src"
cd "$tmp/src"
git checkout --quiet --detach "$pin"
echo "$project $pin $(go version)"

check_build() {
    echo "== $1 =="
    sh tools/check.sh
    wc -c "$out"
    sha256sum "$out"
    go version -m "$out" >"$tmp/build-info"
    for field in "vcs.revision=$pin" "vcs.modified=$2" GOOS=linux GOARCH=arm64 CGO_ENABLED=0; do
        grep -F "$field" "$tmp/build-info"
    done
}

# Run the new main-only diagnostics separately from the repository suite.
# Continue after a 6 GHz failure to compare both copies, then fail the run.
failed=0
check_runtime() {
    echo "== $1 runtime and scan probes =="
    cp "$here/runtime_test.go.in" cmd/uow/shared10_test.go
    go test -count=1 -v -run '^Test(Shared10PreviewReplies|Shared10NeighborReplacement|RuntimeCommandsAndPreview|ProvisioningBoundary|LostUplinkClearsPreviousPortPlan)$' ./cmd/uow
    if ! go test -count=1 -v -run '^TestShared10SixGHz$' ./cmd/uow; then
        failed=1
        echo "FAIL $1 scan and neighbor regression" >&2
    fi
    rm cmd/uow/shared10_test.go
}

check_build 'pinned source' false
if [[ $pin == "$main" ]]; then
    check_runtime 'pinned source'
fi

sed "s|github.com/auzair/unifi-openwrt-sbe1v1k/|github.com/auzair/$project/|g" "$here/payload_test.go.in" >internal/device/shared10_test.go
echo '== unpatched packet negative control =='
if go test -count=1 -run '^TestShared10Inform$' ./internal/device >"$tmp/before" 2>&1; then
    echo 'Negative control unexpectedly passed' >&2; exit 1
fi
for expect in 'partial collector leaked radio_table' '6e ht=20' 'radio_table na cu=2 want 25' \
    'radio_table 6e cu=0 want 10' 'radio_table_stats na cu=2 want 25' 'radio_table_stats 6e cu=0 want 10' 'cross-channel delta'; do
    grep -F "$expect" "$tmp/before" || { cat "$tmp/before"; exit 1; }
done
git apply --check "$here/telemetry.patch"
git apply "$here/telemetry.patch"
if [[ $project == unifi-openwrt-sbe1v1k ]]; then
    git apply --check "$here/unifi-views.patch"
    git apply "$here/unifi-views.patch"
fi
echo '== patched adopted packet =='
go test -count=1 -run '^(TestShared10Inform|TestAdoptedPayloadStats)$' -v ./internal/device
check_build 'review patches and packet fixture' true
if [[ $pin == "$main" ]]; then
    check_runtime 'review patches'
fi
if (( failed )); then
    echo 'FAIL additional scan and neighbor checks. Both repository suites and packet checks completed.' >&2
    exit 1
fi
echo "PASS $project repository suites, packet checks and ARM64 builds"

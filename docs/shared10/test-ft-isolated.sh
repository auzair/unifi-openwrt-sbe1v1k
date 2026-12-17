#!/bin/bash
# SPDX-License-Identifier: GPL-2.0-or-later
# Explicit opt-in for a trusted Linux test host. Never run in a live AP namespace.
set -euo pipefail
cd "$(dirname "$0")/../.."
[[ $(uname -s) == Linux && $EUID -ne 0 ]] || { echo 'Use a non-root Linux account with sudo.' >&2; exit 1; }
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off
unset UOW_FT_NETTEST
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
CGO_ENABLED=0 go test -c -o "$tmp/ftrelay.test" ./internal/ftrelay
sha256sum "$tmp/ftrelay.test"
for name in TestPlumbing TestPlumbingBridgeVLAN; do
    # Have unshare create the namespaces before any privileged test code runs.
    sudo -n /usr/bin/unshare --net --mount --propagation private --pid --fork --mount-proc /bin/sh -eu -c '
        mount -t sysfs -o nosuid,nodev,noexec sysfs /sys
        test "$(id -u)" = 0
        test "$(ls /sys/class/net)" = lo
        test "$(ip -o link | wc -l)" = 1
        echo "Isolated namespace for $1"
        ip -br link
        export UOW_FT_NETTEST=1
        exec setpriv --no-new-privs --inh-caps=-all --ambient-caps=-all --bounding-set=-all,+net_admin,+net_raw "$2" -test.v -test.timeout 40s -test.run "^$1$"
    ' sh "$name" "$tmp/ftrelay.test" 2>&1 | tee "$tmp/$name.log"
    grep -q "^--- PASS: $name (" "$tmp/$name.log"
done

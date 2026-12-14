#!/bin/sh
# SPDX-License-Identifier: GPL-2.0-or-later
# Run on Linux. No AP, controller, secrets or root privileges required.
set -eu
cd "$(dirname "$0")/.."
for script in tools/*.sh deploy/*.sh packaging/files/etc/init.d/* packaging/files/usr/libexec/* packaging/luci/root/usr/libexec/rpcd/*; do
	sh -n "$script"
done
unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
	printf 'Run gofmt on\n%s\n' "$unformatted" >&2
	exit 1
fi
go mod verify
go vet ./...
go test -count=1 ./...
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/unifi-wrt" ./cmd/uow
sh tools/check-mode.sh "$tmp/unifi-wrt"
sh tools/check-service.sh
sh tools/check-install.sh "$tmp/unifi-wrt"
sh tools/build.sh

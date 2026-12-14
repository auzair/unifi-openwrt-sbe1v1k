#!/bin/sh
# SPDX-License-Identifier: GPL-2.0-or-later
# Askey SBE1V1K on OpenWrt qualcommbe/ipq95xx.
set -eu
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=local CGO_ENABLED=0
mkdir -p dist/openwrt/bin
GOOS=linux GOARCH=arm64 go build -trimpath -ldflags='-s -w' -o dist/openwrt/bin/uow-aarch64 ./cmd/uow
echo 'Built dist/openwrt/bin/uow-aarch64'

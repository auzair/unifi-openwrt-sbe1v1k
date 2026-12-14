#!/bin/sh
# SPDX-License-Identifier: GPL-2.0-or-later
# Exercise the OpenWrt service using local fixtures, without a controller.
set -eu
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
sed -e 's|/sys/class/net/br-lan/address|./mac|g' \
	-e 's|/tmp/sysinfo/board_name|./board|g' \
	-e 's|/usr/bin/uow|./agent|g' \
	-e 's|/etc/unifi-openwrt/state|./state|g' \
	packaging/files/etc/init.d/unifi-openwrt > "$tmp/service"
cd "$tmp"
echo 02:00:00:00:00:01 > mac
touch agent
chmod +x agent
# shellcheck disable=SC1091
. ./service

config_load() { :; }
config_get_bool() { export "$1=$test_enabled"; }
config_get() {
	case "$3" in
		inform_url) value=http://192.0.2.1:8080/inform ;;
		uplink_port) value=${test_port-$4} ;;
		wlan_ids) value='Example Guest=3' ;;
		*) value=$4 ;;
	esac
	export "$1=$value"
}
procd_open_instance() { :; }
procd_close_instance() { :; }
procd_set_param() {
	if [ "$1" = command ]; then
		shift
		printf '%s\n' "$@" > args
	fi
}
test_enabled=0
start_service
test ! -e args
test_enabled=1
echo other > board
if start_service 2>/dev/null; then echo 'Accepted wrong board' >&2; exit 1; fi
echo askey,sbe1v1k > board
test_port=lan1
if start_service 2>/dev/null; then echo 'Accepted wrong uplink' >&2; exit 1; fi
test ! -e args
unset test_port
start_service
for arg in ./agent -telemetry-only -ft-relay=false U7PRO wan 'Example Guest=3'; do
	grep -Fxq -e "$arg" args
done
if grep -Eq '^-((apply|mesh-uplink|portal-listen)(=|$)|ft-relay(=true)?$)' args; then
	echo 'Unexpected management flag' >&2
	exit 1
fi
echo 'SBE1V1K service checks passed'

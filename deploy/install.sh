#!/bin/sh
# SPDX-License-Identifier: GPL-2.0-or-later
# Usage: sh deploy/install.sh <OpenWrt-host> <local-config-file|--binary-only> [arm64-binary]
set -eu

host=${1:?OpenWrt host required}
config=${2:?Local config file or --binary-only required}
binary=${3:-dist/openwrt/bin/uow-aarch64}
case "$host" in *[!A-Za-z0-9_.:-]*|'') echo 'Invalid host' >&2; exit 2;; esac
[ -s "$binary" ] || { echo 'Missing ARM64 binary' >&2; exit 2; }

umask 077
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
cp "$binary" "$stage/agent"
cp packaging/files/etc/init.d/unifi-openwrt "$stage/service"
cp tools/check-mode.sh "$stage/check-mode.sh"
cp packaging/files/etc/init.d/unifi-openwrt-recover "$stage/recover"
cp packaging/files/usr/libexec/uow-rollback "$stage/rollback"
if [ "$config" != --binary-only ]; then
	[ -s "$config" ] || { echo 'Missing config' >&2; exit 2; }
	cp "$config" "$stage/unifi-openwrt"
fi
cd "$stage"
if command -v sha256sum >/dev/null; then
	sha256sum ./* > sums
else
	shasum -a 256 ./* > sums
fi

# Validate the uploaded files in a private directory before touching the service.
# shellcheck disable=SC2016
COPYFILE_DISABLE=1 tar cf - ./* | ssh "root@$host" '
	set -eu
	umask 077
	test -f /etc/openwrt_release
	if [ "$(cat /tmp/sysinfo/board_name 2>/dev/null)" != askey,sbe1v1k ]; then
		echo "Expected an Askey SBE1V1K running OpenWrt" >&2
		exit 1
	fi
	for tool in lldpd lldpctl ethtool iw ubus uci jsonfilter hexdump sha256sum; do
		command -v "$tool" >/dev/null || { echo "Missing $tool" >&2; exit 1; }
	done
	[ ! -e /etc/unifi-openwrt/rollback/pending ] || { echo "Provisioning recovery pending" >&2; exit 1; }
	stage=$(mktemp -d /tmp/unifi-wrt.XXXXXX)
	next=""
	cleanup() {
		rm -rf "$stage"
		if [ -n "$next" ]; then rm -f "$next"; fi
	}
	trap cleanup EXIT
	cd "$stage"
	tar xf -
	sha256sum -c sums
	init=/etc/init.d/unifi-openwrt
	conf=/etc/config/unifi-openwrt
	target=/usr/bin/uow
	if [ -e /usr/bin/unifi-wrt ]; then
		echo "Legacy unifi-wrt installation found. Preserve adoption state and follow docs/legacy-migration.md." >&2
		exit 1
	fi
	if [ -f unifi-openwrt ]; then
		if [ -e "$conf" ] || [ -e "$init" ] || [ -e "$target" ]; then
			echo "Existing service found. Use --binary-only for this fork or migrate manually." >&2
			exit 1
		fi
		config_dir=$stage
	else
		config_dir=/etc/config
		test -x "$target"
		test "$(sha256sum < service)" = "$(sha256sum < "$init")" || {
			echo "Installed init script differs from this checkout" >&2; exit 1;
		}
		"$init" enabled
	fi
	get_option() { uci -q -c "$config_dir" get "unifi-openwrt.main.$1"; }
	if [ "$(get_option enabled)" != 1 ] || [ "$(get_option uplink_port)" != wan ] || [ -z "$(get_option inform_url)" ]; then
		echo "Expected enabled=1, uplink_port=wan and an inform_url" >&2
		exit 1
	fi
	next=$(mktemp /usr/bin/uow.XXXXXX)
	cp agent "$next"
	chmod 755 "$next"
	test "$(sha256sum < agent)" = "$(sha256sum < "$next")"
	sh check-mode.sh "$next"
	# Check the requested mode before replacing any service files.
	case "$(get_option apply || true)" in
		""|0) ;;
		1) "$next" -models -apply >/dev/null ;;
		*) echo "Expected apply=0 or apply=1" >&2; exit 1 ;;
	esac
	if [ -e "$target" ]; then
		backup=$(mktemp -d /tmp/unifi-wrt-prev.XXXXXX)
		cp -p "$target" "$backup/agent"
		echo "Previous binary saved in $backup until reboot"
	fi
	if [ -f unifi-openwrt ]; then
		chmod 755 service
		chmod 600 unifi-openwrt
		mv service "$init"
		mv unifi-openwrt "$conf"
		"$init" enable
	fi
    mkdir -p /usr/libexec
    chmod 755 recover rollback
    mv recover /etc/init.d/unifi-openwrt-recover
    mv rollback /usr/libexec/uow-rollback
    case "$("$next" -capabilities)" in
        *\"management_build\":true*) /etc/init.d/unifi-openwrt-recover enable;;
    esac
	mv "$next" "$target"
	next=""
	"$init" restart
'
echo "UniFi OpenWrt service installed on $host"

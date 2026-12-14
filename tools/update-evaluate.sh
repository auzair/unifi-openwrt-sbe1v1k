#!/bin/sh
# SPDX-License-Identifier: GPL-2.0-or-later
# Run on OpenWrt. No network provisioning; credentials and raw state omitted.
# No arguments: evaluation only. Two arguments: verified local APK and SHA256.
set -eu

if [ "$#" -ne 0 ] && [ "$#" -ne 2 ]; then
	echo 'Usage: update-evaluate.sh [absolute-apk-path expected-sha256]' >&2
	exit 2
fi

if [ "$#" -eq 2 ]; then
	pkg=$1; expected=$2
	case "$pkg" in /*) ;; *) echo 'Use an absolute APK path' >&2; exit 2;; esac
	[ -f "$pkg" ] || { echo 'APK missing'; exit 1; }
	actual=$(sha256sum "$pkg" | awk '{print $1}')
	[ "$actual" = "$expected" ] || { echo 'SHA256 mismatch; upgrade canceled'; exit 1; }
	printf '\n=== Upgrade preparation ===\n'
	[ ! -e /etc/unifi-openwrt/rollback/pending ] || { echo 'Persistent rollback pending; upgrade canceled'; exit 1; }
	for f in /tmp/unifi-rollback-*.sh; do
		[ -f "$f" ] || continue
		id=${f#/tmp/unifi-rollback-}; id=${id%.sh}
		[ -f "/tmp/unifi-ok-$id" ] || { echo 'Provisioning rollback pending; upgrade canceled'; exit 1; }
	done
	service=/etc/init.d/unifi-openwrt
	was_running=0
	if pidof uow >/dev/null 2>&1; then
		was_running=1
		"$service" stop
	fi
	resume_on_abort() {
		if [ "$was_running" = 1 ]; then
			"$service" start || echo 'Could not restart the previous service' >&2
		fi
	}
	trap resume_on_abort EXIT
	for i in 1 2 3 4 5; do pidof uow >/dev/null 2>&1 || break; sleep 1; done
	if pidof uow >/dev/null 2>&1; then echo 'Daemon still running; upgrade canceled'; exit 1; fi
	available=$(awk '/^MemAvailable:/ {print $2}' /proc/meminfo)
	if [ -n "$available" ] && [ "$available" -lt 16384 ]; then
		echo "Upgrade canceled: ${available} KiB available after stopping uow; need 16384 KiB" >&2
		exit 1
	fi
	backup_dir=$(mktemp -d /tmp/uow-backup.XXXXXX)
	chmod 700 "$backup_dir"
	sysupgrade -b "$backup_dir/config.tar.gz"
	chmod 600 "$backup_dir/config.tar.gz"
	echo "Private configuration backup: $backup_dir/config.tar.gz (copy off-device securely)"
	free
	df -k /overlay /tmp
	uci set unifi-openwrt.main.apply=0
    uci set unifi-openwrt.main.telemetry_only=1
    for key in mesh_uplink ft_relay apply_snmp snmp_temperature; do uci set "unifi-openwrt.main.$key=0"; done
    uci -q delete unifi-openwrt.main.portal_listen || true
	uci commit unifi-openwrt
	sync
	trap - EXIT
	apk add --allow-untrusted "$pkg"
	[ "$(uci -q get unifi-openwrt.main.apply)" = 0 ] || { echo 'Provisioning not disabled; service will not be started by this script'; exit 1; }
	if [ "$(uci -q get unifi-openwrt.main.enabled || true)" = 1 ]; then
		/etc/init.d/unifi-openwrt enable
		/etc/init.d/unifi-openwrt restart
		sleep 15
	fi
fi

printf '\n=== Package, uptime and resources ===\n'
apk list --installed 2>/dev/null | grep '^unifi-openwrt-' || true
sha256sum /usr/bin/uow
uptime
free
df -k /overlay /tmp
du -k /usr/bin/uow
du -sk /etc/unifi-openwrt/state /etc/unifi-openwrt/state/system_cfg.history 2>/dev/null || true
printf '\n=== Settings (non-secret) ===\n'
for key in enabled apply apply_snmp legacy_auto_trunk legacy_port_profiles history_keep plan_verbose background_scan scan_min_memory_mib inform_trace led_locate; do
	printf '%s=%s\n' "$key" "$(uci -q get unifi-openwrt.main.$key || echo default)"
done
printf '\n=== Runtime ===\n'
uow -status || true
if [ -e /etc/unifi-openwrt/rollback/pending ]; then echo 'rollback_pending=yes'; else echo 'rollback_pending=no'; fi
printf '\n=== Hardware ===\n'
uow -doctor || true
printf '\n=== VLAN plan (read-only) ===\n'
if [ -s /etc/unifi-openwrt/state/system_cfg.txt ]; then
	uow -validate /etc/unifi-openwrt/state/system_cfg.txt && echo 'preflight=PASS' || echo 'preflight=BLOCKED'
else
	echo 'preflight=NO_CONTROLLER_CONFIG'
fi
printf '\n=== Mesh downlink inventory (no SSIDs or keys) ===\n'
if [ -s /etc/unifi-openwrt/state/system_cfg.txt ]; then
	awk -F= '
		$1 == "mesh.status" { enabled = ($2 == "enabled") }
		$1 ~ /^wireless\.[0-9]+\.usage$/ && $2 == "downlink" {
			split($1, key, "."); downlink[key[2]] = 1
		}
		$1 ~ /^wireless\.[0-9]+\.(vwire|wds|status)$/ {
			split($1, key, "."); settings[key[2], key[3]] = ($2 == "enabled")
		}
		END {
			printf "controller_mesh_enabled=%d\n", enabled
			for (row in downlink)
				printf "row=%s enabled=%d vwire=%d wds=%d\n", row, settings[row,"status"], settings[row,"vwire"], settings[row,"wds"]
		}' /etc/unifi-openwrt/state/system_cfg.txt
else
	echo 'No controller configuration received'
fi
printf '\n=== Hardware VLAN table (no MAC inventory) ===\n'
if command -v swconfig >/dev/null 2>&1; then
	for sw in $(swconfig list | awk '/^Found: / {print $2}'); do
		echo "$sw"
		swconfig dev "$sw" show | awk '/^[[:space:]]*VLAN [0-9]+:|^[[:space:]]*vid:|^[[:space:]]*ports:|^[[:space:]]*link:/'
	done
fi
printf '\n=== Local VLAN bridge and interface counts ===\n'
ip link show | awk '/^[0-9]+: br-uow[0-9]+:/ {print $2}'
iw dev 2>/dev/null | awk '/^[[:space:]]*type AP$/ {n++} END {print "AP interfaces=" n+0}'
if command -v bridge >/dev/null 2>&1; then bridge vlan show || true; fi
printf '\n=== WLAN bridge paths and association counts ===\n'
for path in /sys/class/net/br-uow*/brif; do
	[ -d "$path" ] || continue
	br=${path%/brif}
	printf '%s\n' "${br##*/}"
	for link in "$path"/*; do
		[ -e "$link" ] || continue
		iface=${link##*/}
		if iw dev "$iface" info >/dev/null 2>&1; then
			count=$(iw dev "$iface" station dump 2>/dev/null | awk '/^Station / {n++} END {print n+0}')
			printf '  %s associated=%s\n' "$iface" "$count"
		else
			printf '  %s\n' "$iface"
		fi
	done
done
printf '\n=== Guest interface rules and QoS interface counters ===\n'
nft list set bridge unifi_guest guest_ifs 2>/dev/null || true
nft list chain bridge unifi_qos forward_hook 2>/dev/null | awk '/[io]ifname.*counter/ {print}'
printf '\n=== Controller QoS row identity check ===\n'
if [ -r /etc/unifi-openwrt/state/system_cfg.txt ]; then
	awk -F= '
	/^wireless\.[0-9]+\.(id|devname)=/ {
		split($1,k,"."); w[k[2],k[3]]=$2; wlans[k[2]]=1
	}
	/^qos\.vap\.[0-9]+\.(id|devname)=/ {
		split($1,k,"."); q[k[3],k[4]]=$2; rows[k[3]]=1
	}
	END {
		for (n in rows) {
			matches=0
			for (m in wlans) {
				if (w[m,"id"]!="" && w[m,"id"]==q[n,"id"] && w[m,"devname"]==q[n,"devname"]) matches++
			}
			printf "row=%d same_id=%d same_devname=%d matching_wireless_rows=%d\n", n, (w[n,"id"]!="" && w[n,"id"]==q[n,"id"]), (w[n,"devname"]!="" && w[n,"devname"]==q[n,"devname"]), matches
		}
	}' /etc/unifi-openwrt/state/system_cfg.txt
fi
printf '\n=== Controller switch profile fields (allowlisted) ===\n'
if [ -r /etc/unifi-openwrt/state/system_cfg.txt ]; then
	awk -F= '
		/^switch\.(status|vlan\.status)=/ && $2 ~ /^(enabled|disabled)$/ {print}
		/^switch\.vlan\.[0-9]+\.id=/ && $2 ~ /^[0-9]+$/ {print}
		/^switch\.vlan\.[0-9]+\.port\.[0-9]+\.mode=/ && $2 ~ /^(tagged|untagged|exclude)$/ {print}
		/^switch\.port\.[0-9]+\.(status|opmode)=/ && $2 ~ /^(enabled|disabled|switch)$/ {print}
	' /etc/unifi-openwrt/state/system_cfg.txt
fi
printf '\n=== SNMP listener count ===\n'
netstat -lnu 2>/dev/null | awk '$4 ~ /:161$/ {n++} END {print n+0}'
printf '\n=== Recent kernel resource/storage warnings ===\n'
dmesg | grep -Ei 'out of memory|oom-kill|I/O error|EXT4-fs error|reset.*USB|blocked for more than' | tail -15 || true
printf '\n=== End (no network settings changed by evaluation) ===\n'

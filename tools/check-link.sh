#!/bin/sh
# SPDX-License-Identifier: GPL-2.0-or-later
# Read-only link checks on OpenWrt. Use the same physical uplink as UniFi.
set -eu
interval=${INTERVAL:-10}
case "$interval" in ''|*[!0-9]*) exit 2;; esac
[ "$interval" -ge 1 ] && [ "$interval" -le 300 ] || exit 2
usage() {
	echo "Usage: sh $0 netdev DEVICE" >&2
	exit 2
}
[ "$#" = 2 ] && [ "$1" = netdev ] || usage
case "$2" in ''|.|..|*/*) usage;; esac

sample() {
	rx=$(cat "/sys/class/net/$2/statistics/rx_bytes") || return 1
	tx=$(cat "/sys/class/net/$2/statistics/tx_bytes") || return 1
	echo "$rx $tx"
}

echo 'LLDP neighbours (local interface and remote port)'
if command -v lldpcli >/dev/null 2>&1; then
	if neighbours=$(lldpcli show neighbors); then
		echo "$neighbours" | awk '/^Interface:|^[[:space:]]+(PortID|PortDescr):/ {print; found=1} END {if (!found) print "No neighbours reported"}'
	else echo 'lldpcli query failed'; fi
else echo 'lldpcli unavailable'; fi

echo '802.11k neighbour entries per AP interface (hostapd list)'
if command -v ubus >/dev/null 2>&1 && command -v jsonfilter >/dev/null 2>&1; then
	if objects=$(ubus list 'hostapd.*'); then
		[ -n "$objects" ] || echo 'No hostapd BSS objects'
		for obj in $objects; do
			if report=$(ubus call "$obj" rrm_nr_list) && jsonfilter -s "$report" -e '@.list' >/dev/null; then
				n=$(jsonfilter -s "$report" -e '@.list[*][0]' | awk 'NF { n++ } END {print n+0}')
				echo "$obj: $n"
			else echo "$obj: neighbour list unavailable"; fi
		done
	else echo 'hostapd object lookup failed'; fi
else echo 'ubus or jsonfilter unavailable'; fi

# Association counters use the AP's perspective. Keep them separate from
# the uplink, where the same packet may be counted again.
stations() {
	command -v iw >/dev/null 2>&1 || return 0
	ifaces=$(iw dev | awk '$1=="Interface" {dev=$2} $1=="type" && $2=="AP" {print dev}')
	for iface in $ifaces; do
		if dump=$(iw dev "$iface" station dump); then
			echo "$dump" | awk -v iface="$iface" '
				$1=="Station" {n++}
				$1=="rx" && $2=="bytes:" {rx+=$3}
				$1=="tx" && $2=="bytes:" {tx+=$3}
				END {printf "%s stations=%d rx_bytes=%.0f tx_bytes=%.0f\n",iface,n,rx,tx}'
		else echo "$iface: station counters unavailable"; fi
	done
}

resources() {
	awk '/^MemAvailable:/ {print}' /proc/meminfo
	for pid in $(pidof uow || :); do
		[ -r "/proc/$pid/status" ] || continue
		awk -v pid="$pid" '/^(VmRSS|VmHWM|RssAnon|Threads):/ {print "uow pid=" pid, $0}' "/proc/$pid/status" || :
	done
}

echo "Sampling $* for ${interval}s (bytes and decimal Mbit/s, from the AP port)"
stations
if [ "${ALIGN_5MIN:-0}" = 1 ]; then
	[ "$interval" = 300 ] || { echo 'ALIGN_5MIN=1 requires INTERVAL=300' >&2; exit 2; }
	now=$(date +%s)
	delay=$(( (300 - now % 300) % 300 ))
	echo "Waiting ${delay}s for the next five-minute boundary"
	sleep "$delay"
fi
resources
date -u
before=$(sample "$@") || { echo 'Initial byte counters unavailable' >&2; exit 1; }
read -r start rest < /proc/uptime
sleep "$interval"
date -u
after=$(sample "$@") || { echo 'Final byte counters unavailable' >&2; exit 1; }
read -r finish rest < /proc/uptime
resources
stations
awk -v start="$start" -v finish="$finish" -v before="$before" -v after="$after" 'BEGIN {
	split(before,a); split(after,b)
	print "             RX bytes              TX bytes"
	printf "start %16s %21s\nend   %16s %21s\n",a[1],a[2],b[1],b[2]
	dt=finish-start; rx=b[1]-a[1]; tx=b[2]-a[2]
	if (dt<=0 || rx<0 || tx<0) {print "Counter reset or invalid interval; repeat sample"; exit 1}
	printf "%.2f seconds: RX %.0f bytes (%.3f Mbit/s), TX %.0f bytes (%.3f Mbit/s)\n",dt,rx,rx*8/dt/1000000,tx,tx*8/dt/1000000
}'

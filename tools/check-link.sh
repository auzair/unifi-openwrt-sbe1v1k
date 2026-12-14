#!/bin/sh
# SPDX-License-Identifier: GPL-2.0-or-later
# Read-only link checks on OpenWrt. Use the same physical uplink as UniFi.
set -eu
interval=${INTERVAL:-10}
case "$interval" in ''|*[!0-9]*) exit 2;; esac
[ "$interval" -ge 1 ] && [ "$interval" -le 300 ] || exit 2
usage() {
	echo "Usage: sh $0 netdev DEVICE | switch SWITCH PORT" >&2
	exit 2
}
case "${1:-}" in
netdev) [ "$#" = 2 ] || usage
	case "$2" in ''|.|..|*/*) usage;; esac ;;
switch) [ "$#" = 3 ] || usage
	case "$3" in ''|*[!0-9]*) usage;; esac ;;
*) usage ;;
esac

sample() {
	if [ "$1" = netdev ]; then
		rx=$(cat "/sys/class/net/$2/statistics/rx_bytes") || return 1
		tx=$(cat "/sys/class/net/$2/statistics/tx_bytes") || return 1
		echo "$rx $tx"
	else
		swconfig dev "$2" port "$3" get mib | awk '
			$1 == "RxGoodByte" && $2 == ":" { rx=$3 }
			$1 == "TxByte" && $2 == ":" { tx=$3 }
			END { if (rx !~ /^[0-9]+$/ || tx !~ /^[0-9]+$/) exit 1; print rx,tx }'
	fi
}

observe_ports() {
	[ "$1" = switch ] && [ -n "${OBSERVE_PORTS:-}" ] || return 0
	for port in $OBSERVE_PORTS; do
		case "$port" in ''|*[!0-9]*) continue;; esac
		[ "$port" != "$3" ] || continue
		if counters=$(sample switch "$2" "$port"); then
			printf '%s %s\n' "$port" "$counters"
		fi
	done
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
ports_before=$(observe_ports "$@")
sleep "$interval"
date -u
after=$(sample "$@") || { echo 'Final byte counters unavailable' >&2; exit 1; }
read -r finish rest < /proc/uptime
ports_after=$(observe_ports "$@")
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


if [ "$1" = switch ] && [ -n "${OBSERVE_PORTS:-}" ]; then
	printf '\nAdditional switch ports (bytes, read just after uplink samples)\n'
	printf '%s\n---\n%s\n' "$ports_before" "$ports_after" | awk '
		$0 == "---" { second=1; next }
		NF != 3 { next }
		!second { rx[$1]=$2; tx[$1]=$3; next }
		{
			seen[$1]=1
			if (!($1 in rx) || $2<rx[$1] || $3<tx[$1]) {
				printf "port %s: missing baseline or counter reset\n", $1
				next
			}
			printf "port %s: RX %.0f bytes, TX %.0f bytes\n", $1, $2-rx[$1], $3-tx[$1]
		}
		END { for (port in rx) if (!(port in seen)) printf "port %s: missing final sample\n", port }
	'
fi

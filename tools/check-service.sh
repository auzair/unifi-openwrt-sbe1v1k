#!/bin/sh
# SPDX-License-Identifier: GPL-2.0-or-later
# Exercise the Askey service with local fixtures, without a controller.
set -eu
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
sed -e 's|/sys/class/net/br-lan/address|./mac|g' \
	-e 's|/tmp/sysinfo/board_name|./board|g' \
	-e 's|/usr/bin/uow|./agent|g' \
	-e 's|/etc/unifi-openwrt/state|./state|g' \
	-e 's|/usr/libexec/uow-rollback|./rollback|g' \
	-e 's|/etc/rc.d/S17unifi-openwrt-recover|./recover|g' \
	-e 's|/etc/unifi-openwrt/rollback/pending|./pending|g' \
	-e 's|/etc/unifi-openwrt/mesh-link.sh|./mesh|g' \
	-e 's|/etc/unifi-openwrt/snmpd.conf|./snmpd.conf|g' \
	-e 's|/etc/init.d/snmpd|./stock-snmpd|g' \
	-e 's|/usr/sbin/snmpd|./snmpd|g' \
	-e 's|/var/lib/snmp|./snmp-data|g' \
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
	setting=$(awk -v k="$3=" 'index($0,k)==1 {print substr($0,length(k)+1); exit}' options)
	if [ -z "$setting" ]; then
		case "$3" in
			inform_url) setting=http://192.0.2.1:8080/inform ;;
			wlan_ids) setting='Example Guest=3' ;;
			*) setting=$4 ;;
		esac
	fi
	export "$1=$setting"
}
procd_open_instance() { instance=${1-main}; echo "$instance" >> instances; }
procd_close_instance() { :; }
procd_set_param() {
	if [ "$1" = command ]; then shift; printf '%s\n' "$@" > "args.$instance"; fi
}
procd_append_param() {
	if [ "$1" = command ]; then shift; printf '%s\n' "$@" >> "args.$instance"; fi
}
reset() { : > options; : > instances; rm -f args.*; }
reject() {
	if start_service > error 2>&1; then echo "Unexpected service start: $*" >&2; exit 1; fi
	grep -Fq "$1" error || { cat error >&2; exit 1; }
	test ! -s instances
}
has() { grep -Fxq -e "$1" args.main; }
reset
test_enabled=0
start_service
test ! -s instances
test_enabled=1
echo other > board
reject 'requires an Askey'
echo askey,sbe1v1k > board
echo uplink_port=lan1 > options
reject 'Expected uplink_port=wan'
reset
start_service
for arg in ./agent -background-scan=true -manage-neighbors=false U7PRO wan 'Example Guest=3' -profile-caps=true :2222; do has "$arg"; done
if grep -Eq '^-(apply|mesh-uplink|portal-listen|ft-relay|apply-snmp|snmp-temperature)(=true|$)' args.main; then
	echo 'Management enabled by default' >&2; exit 1
fi
if has -discovery; then echo 'Discovery enabled by default' >&2; exit 1; fi
reset
echo discovery=invalid > options
reject 'Invalid discovery'
reset
printf '%s\n' discovery=1 discovery_from=192.0.2.10 > options
start_service
for arg in -discovery -discovery-from 192.0.2.10; do has "$arg"; done
for setting_pair in apply=1 mesh_uplink=1 ft_relay=1 portal_listen=:8882 apply_snmp=1 snmp_temperature=1; do
	reset
	echo "$setting_pair" > options
	reject 'only available on develop'
done
reset
echo apply=invalid > options
reject 'only available on develop'
reset
cat > options <<'EOF'
apply=0
led_mapping=status:green
plan_verbose=1
profile_caps=0
background_scan=0
manage_neighbors=1
ssh_port=2223
console=192.0.2.2
hw_caps=16384
history_keep=2
inform_every=5
inform_trace=1
EOF
start_service
for arg in -led-mapping status:green -plan-verbose=true -profile-caps=false -background-scan=false -manage-neighbors=true :2223 192.0.2.2 16384 5s -inform-trace=true; do has "$arg"; done
if has -apply; then echo "Unexpected provisioning" >&2; exit 1; fi
reset
# A leftover config must never start SNMP or touch the stock service
# with apply=0.
logger() { :; }
echo fixture > snmpd.conf
touch snmpd
printf '%s\n' '#!/bin/sh' 'echo "$1" >> stock-calls' > stock-snmpd
chmod +x snmpd stock-snmpd
start_service
test ! -e args.snmp && test ! -e stock-calls || exit 1
reset
echo manage_neighbors=invalid > options
reject 'Invalid boolean'
reset
echo profile_caps=invalid > options
reject 'Invalid boolean'
reset
echo ssh_port=65536 > options
if start_service >/dev/null 2>&1; then echo 'Invalid adoption port accepted' >&2; exit 1; fi
test ! -s instances
echo 'SBE1V1K main service checks passed'

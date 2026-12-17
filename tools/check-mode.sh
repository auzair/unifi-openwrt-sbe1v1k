#!/bin/sh
# SPDX-License-Identifier: GPL-2.0-or-later
# Exercise flag validation. -models exits before opening a session or reading an AP.
set -eu
binary=${1:?Path to native unifi-wrt binary required}

reject() {
	expected=$1
	shift
	if message=$("$binary" -models "$@" 2>&1); then
		echo "Unexpectedly accepted $*" >&2
		exit 1
	fi
	case "$message" in
		*"$expected"*) ;;
		*) echo "Unexpected error for $* ($message)" >&2; exit 1 ;;
	esac
}

"$binary" -models -ap local -telemetry-only -ft-relay=false >/dev/null
"$binary" -models -ap local -telemetry-only -wlan-ids 'Example=2,Example Guest=3' >/dev/null
reject 'unexpected positional argument' unknown-subcommand
reject 'bad -wlan-ids mapping' -ap local -telemetry-only -wlan-ids 'Example=0'
accept() { "$binary" -models -ap local "$@" >/dev/null; }
accept
accept -telemetry-only=false
accept -telemetry-only=false -apply
accept -telemetry-only=false -apply -mesh-uplink -ft-relay -portal-listen :8882
accept -telemetry-only=false -apply-snmp -snmp-temperature
for option in -apply -mesh-uplink -ft-relay -portal-listen=:8882 -apply-snmp -snmp-temperature; do
    reject 'telemetry-only conflicts' -ap local -telemetry-only "$option"
done
for option in -mesh-uplink -ft-relay -portal-listen=:8882; do
    reject 'apply is required' -ap local -telemetry-only=false "$option"
done
echo 'Development mode checks passed'

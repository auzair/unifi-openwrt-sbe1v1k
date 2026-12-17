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
reject 'does not apply UniFi settings' -ap local -telemetry-only -apply
reject 'requires -telemetry-only' -ap local
reject 'cannot start a guest portal or mesh uplink' -ap local -telemetry-only -mesh-uplink
reject 'cannot start a guest portal or mesh uplink' -ap local -telemetry-only -portal-listen :8882
reject 'does not run the FT relay' -ap local -telemetry-only -ft-relay
reject 'cannot start a guest portal or mesh uplink' -ap local -telemetry-only -apply-snmp
reject 'cannot start a guest portal or mesh uplink' -ap local -telemetry-only -snmp-temperature
echo 'Telemetry mode checks passed'

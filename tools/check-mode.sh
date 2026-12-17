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

accept() { "$binary" -models -ap local "$@" >/dev/null; }
accept
accept -apply=0
accept -manage-neighbors=true
accept -apply=false -wlan-ids 'Example=2,Example Guest=3' -background-scan=true -manage-neighbors=false
reject 'unexpected positional argument' unknown-subcommand
reject 'bad -wlan-ids mapping' -ap local -wlan-ids 'Example=0'
for option in -mesh-uplink -ft-relay -portal-listen=:8882 -apply-snmp -snmp-temperature; do
	reject 'apply is required' -ap local "$option"
done
reject 'only available on develop' -ap local -apply=1
reject 'only available on develop' -ap local -apply -apply-snmp
echo 'Main mode checks passed'

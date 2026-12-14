// SPDX-License-Identifier: GPL-2.0-or-later

package main

import (
	"github.com/auzair/unifi-openwrt-sbe1v1k/internal/openwrt"
	"testing"
)

func TestTelemetryRejectsEveryControlOption(t *testing.T) {
	for name, mode := range map[string]runMode{
		"apply": {apply: true}, "portal": {portal: ":8882"},
		"mesh": {mesh: true}, "ft": {ft: true}, "snmp": {snmp: true},
		"temperature extension": {temperature: true},
	} {
		t.Run(name, func(t *testing.T) {
			mode.real, mode.telemetry = true, true
			if mode.validate() == nil {
				t.Fatal("accepted a control option in telemetry mode")
			}
		})
	}
	if err := (runMode{real: true, telemetry: true}).validate(); err != nil {
		t.Fatal(err)
	}
}

func TestManagementBuildBoundary(t *testing.T) {
	preview := runMode{real: true}
	control := runMode{real: true, apply: true, ft: true, mesh: true, portal: ":8882"}
	for _, mode := range []runMode{preview, control} {
		if accepted := mode.validate() == nil; accepted != managementBuild {
			t.Fatalf("mode %+v accepted=%v managementBuild=%v", mode, accepted, managementBuild)
		}
	}
	for _, mode := range []runMode{{real: true, ft: true}, {real: true, mesh: true}, {real: true, portal: ":8882"}} {
		if mode.validate() == nil {
			t.Fatalf("runtime control without apply accepted: %+v", mode)
		}
	}
}

func TestLostUplinkClearsPreviousPortPlan(t *testing.T) {
	oldUplink, oldPorts := detectedUplink, switchPorts
	defer func() { detectedUplink, switchPorts = oldUplink, oldPorts }()
	detectedUplink = "wan"
	switchPorts = map[int]string{2: "lan1"}
	refreshPortMapping(&openwrt.Snapshot{})
	if detectedUplink != "" || switchPorts != nil {
		t.Fatal("a lost gateway retained the previous port plan")
	}
}

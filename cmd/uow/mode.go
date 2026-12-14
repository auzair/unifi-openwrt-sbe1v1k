// SPDX-License-Identifier: GPL-2.0-or-later

package main

import "fmt"

// Only the develop branch enables management. Its CLI and service still
// default to telemetry, and applying settings requires explicit opt-in.
const managementBuild = false

type runMode struct {
	real, telemetry, apply, ft, mesh, snmp, temperature bool
	portal                                              string
}

func (m runMode) validate() error {
	if !managementBuild {
		if m.apply {
			return fmt.Errorf("this unifi-wrt build does not apply UniFi settings to OpenWrt")
		}
		if m.real && !m.telemetry {
			return fmt.Errorf("reporting a real OpenWrt AP requires -telemetry-only")
		}
		if m.ft {
			return fmt.Errorf("this telemetry build does not run the FT relay")
		}
		if m.mesh || m.portal != "" || m.snmp || m.temperature {
			return fmt.Errorf("-telemetry-only cannot start a guest portal or mesh uplink, or configure SNMP")
		}
	}
	if m.telemetry && (m.apply || m.ft || m.mesh || m.portal != "" || m.snmp || m.temperature) {
		return fmt.Errorf("-telemetry-only conflicts with management options")
	}
	if !m.apply && (m.ft || m.mesh || m.portal != "") {
		return fmt.Errorf("-apply is required for the portal, mesh uplink and FT relay")
	}
	if m.temperature && !m.snmp && !m.apply {
		return fmt.Errorf("-snmp-temperature requires -apply or -apply-snmp")
	}
	return nil
}

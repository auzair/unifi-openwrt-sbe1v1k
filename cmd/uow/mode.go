// SPDX-License-Identifier: GPL-2.0-or-later

package main

import "fmt"

// Runtime commands are available on both branches. Provisioning is opt-in on develop.
const managementBuild = false

type runMode struct {
	apply, ft, mesh, snmp, temperature bool
	portal                             string
}

func (m runMode) validate() error {
	if m.apply && !managementBuild {
		return fmt.Errorf("-apply is only available on develop")
	}
	if !m.apply && (m.ft || m.mesh || m.portal != "" || m.snmp || m.temperature) {
		return fmt.Errorf("-apply is required for the portal, mesh uplink, FT relay and SNMP options")
	}
	return nil
}

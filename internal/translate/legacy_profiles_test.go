// SPDX-License-Identifier: GPL-2.0-or-later
package translate

import "testing"

func TestLegacyDownlinkLifecycle(t *testing.T) {
	cur := UCI{"network.lan.device": "br-test", "network.bridge": "device", "network.bridge.type": "bridge", "network.bridge.name": "br-test", "network.bridge.ports": "eth9.1", "network.switch": "switch", "network.switch.name": "switch2", "network.switch.enable_vlan": "1", "network.native": "switch_vlan", "network.native.device": "switch2", "network.native.vlan": "1", "network.native.ports": "3t 5 6"}
	f := Features{LegacyAutoTrunk: true, LegacyProfiles: true, LegacyVLANPaths: map[string]string{}, LegacySwitch: "switch2", LegacyCPU: 3, LegacyUplink: 5, LegacyCPUDevice: "eth9", LegacyNativeVLAN: 1, LegacyCapacity: 4, LegacySlots: map[int]int{1: 1}, LegacyPorts: map[int]string{1: "5 6 3t"}, LegacyDownlinks: map[int]int{1: 6}}
	cfg := ParseCfg(`switch.status=enabled
switch.vlan.status=enabled
switch.port.1.opmode=switch
switch.vlan.1.id=1
switch.vlan.2.id=90
switch.vlan.1.port.1.mode=tagged
switch.vlan.2.port.1.mode=untagged`)
	apply := func(r Result) {
		t.Helper()
		if r.Blocked != "" || r.PortProfilesPending {
			t.Fatalf("profile blocked: %+v", r)
		}
		for _, op := range r.Ops {
			if op.Del {
				delete(cur, op.Key)
			} else {
				cur[op.Key] = op.Value
			}
		}
	}
	r := Plan(cfg, cur, f)
	if r.SwitchCheck == nil || r.SwitchCheck.PVID[6] != 90 {
		t.Fatalf("verification missing: %+v", r)
	}
	apply(r)
	if cur["network.native.ports"] != "3t 5 6t" || cur["network.uowtrunk90.ports"] != "3t 5t 6" {
		t.Fatal(cur)
	}
	f.LegacySlots[2] = 90
	f.LegacyPorts[1] = cur["network.native.ports"]
	f.LegacyPorts[2] = cur["network.uowtrunk90.ports"]
	f.LegacyVLANPaths["90"] = "eth9.90"
	r = Plan(cfg, cur, f)
	if r.Blocked != "" || len(r.Ops) != 0 {
		t.Fatalf("second apply: %+v", r)
	}
	delete(cfg, "switch.vlan.1.port.1.mode")
	delete(cfg, "switch.vlan.2.port.1.mode")
	apply(Plan(cfg, cur, f))
	if cur["network.native.ports"] != "3t 5 6" || cur["network.uowtrunk90.ports"] != "3t 5t" || hasLegacyProfileState(cur) {
		t.Fatalf("removing profile: %+v", cur)
	}
	cfg["switch.vlan.1.port.99.mode"] = "untagged"
	r = Plan(cfg, cur, f)
	if r.Blocked == "" || len(r.Ops) > 0 {
		t.Fatal("unidentified port accepted")
	}
}

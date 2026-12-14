// SPDX-License-Identifier: GPL-2.0-or-later
package translate

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Only explicit port assignments carry intent. Never infer a physical jack
// from the controller index or extend the native management VLAN to the CPU.
func legacyMemberships(cfg Cfg, f Features, wlanIDs []string) (map[string]map[int]string, []string, error) {
	if !f.LegacyAutoTrunk || len(f.LegacyDownlinks) == 0 || cfg["switch.status"] != "enabled" || cfg["switch.vlan.status"] != "enabled" {
		return nil, nil, fmt.Errorf("legacy port profiles require a confirmed uplink and enabled VLAN trunk")
	}
	byVID := map[string]map[int]string{}
	native := map[int]int{}
	all := map[string]bool{}
	for _, id := range wlanIDs {
		all[id] = true
	}
	for _, p := range indices(cfg, "switch.port") {
		prefix := "switch.port." + p + "."
		if cfg[prefix+"status"] == "disabled" || cfg[prefix+"opmode"] == "disabled" {
			return nil, nil, fmt.Errorf("legacy port disable is unsupported")
		}
	}
	seen := map[string]bool{}
	for _, v := range indices(cfg, "switch.vlan") {
		prefix := "switch.vlan." + v + "."
		id := cfg[prefix+"id"]
		if !validVLANID(id) || seen[id] {
			return nil, nil, fmt.Errorf("invalid or duplicate switch VLAN ID")
		}
		seen[id] = true
		for _, p := range indices(cfg, "switch.vlan."+v+".port") {
			idx, err := strconv.Atoi(p)
			jack, known := f.LegacyDownlinks[idx]
			mode := cfg[prefix+"port."+p+".mode"]
			if err != nil || !known || jack == f.LegacyUplink || jack == f.LegacyCPU || cfg[prefix+"status"] == "disabled" {
				return nil, nil, fmt.Errorf("unconfirmed downlink or disabled VLAN in port profile")
			}
			if mode != "tagged" && mode != "untagged" && mode != "exclude" {
				return nil, nil, fmt.Errorf("unsupported switch VLAN mode")
			}
			if byVID[id] == nil {
				byVID[id] = map[int]string{}
			}
			byVID[id][jack] = mode
			if _, ok := native[jack]; !ok {
				native[jack] = 0
			}
			if mode == "untagged" {
				native[jack]++
			}
			if mode != "exclude" && id != strconv.Itoa(f.LegacyNativeVLAN) {
				all[id] = true
			}
		}
	}
	for _, n := range native {
		if n != 1 {
			return nil, nil, fmt.Errorf("each managed downlink requires exactly one explicit native VLAN")
		}
	}
	ids := make([]string, 0, len(all))
	for id := range all {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return byVID, ids, nil
}

func legacyPortOps(m map[string]map[int]string, f Features, cur, shadow UCI, ops []Op) ([]Op, error) {
	if f.LegacyVLANPaths == nil || f.LegacyCapacity < 2 {
		return nil, fmt.Errorf("switch VLAN capability unavailable")
	}
	managed := map[int]bool{}
	for _, ports := range m {
		for p := range ports {
			managed[p] = true
		}
	}
	slots := map[int]bool{}
	seen := map[string]bool{}
	nativeOK := false
	enabled := false
	for k, v := range shadow {
		if shadow[k+".device"] != f.LegacySwitch && !(v == "switch" && shadow[k+".name"] == f.LegacySwitch) {
			continue
		}
		if v == "switch" && shadow[k+".enable_vlan"] == "1" {
			enabled = true
		}
		if v == "switch_port" {
			port, e := strconv.Atoi(shadow[k+".port"])
			if e == nil && managed[port] && shadow[k+".pvid"] != "" {
				return nil, fmt.Errorf("explicit local switch PVID requires reconciliation")
			}
		}
		if v != "switch_vlan" {
			continue
		}
		slot, e := strconv.Atoi(shadow[k+".vlan"])
		id := shadow[k+".vid"]
		if id == "" {
			id = shadow[k+".vlan"]
		}
		before := canonicalSwitchPorts(shadow[k+".ports"])
		if e != nil || before == "" || seen[id] || !validVLANID(id) {
			return nil, fmt.Errorf("ambiguous persistent switch VLAN")
		}
		seen[id] = true
		if _, existing := cur[k]; existing {
			if slots[slot] || strconv.Itoa(f.LegacySlots[slot]) != id || before != canonicalSwitchPorts(f.LegacyPorts[slot]) {
				return nil, fmt.Errorf("switch VLAN state differs from persistent configuration")
			}
			slots[slot] = true
		}
		baseline := before
		saved := cur[k+".uow_profile_base"]
		if saved != "" {
			if before != cur[k+".uow_profile_last"] || canonicalSwitchPorts(saved) != saved {
				return nil, fmt.Errorf("local switch membership changed since the last profile apply")
			}
			baseline = saved
		}
		members := map[int]string{}
		for _, token := range strings.Fields(baseline) {
			port, _ := strconv.Atoi(strings.TrimSuffix(token, "t"))
			members[port] = token
		}
		if id == strconv.Itoa(f.LegacyNativeVLAN) {
			nativeOK = members[f.LegacyCPU] == strconv.Itoa(f.LegacyCPU)+"t" && members[f.LegacyUplink] == strconv.Itoa(f.LegacyUplink)
		}
		for port := range managed {
			mode := m[id][port]
			if mode == "" {
				if members[port] == strconv.Itoa(port) {
					return nil, fmt.Errorf("controller omits existing native VLAN on a managed port")
				}
				continue
			}
			if id != strconv.Itoa(f.LegacyNativeVLAN) && mode != "exclude" && members[f.LegacyUplink] != strconv.Itoa(f.LegacyUplink)+"t" {
				return nil, fmt.Errorf("downlink VLAN lacks a confirmed uplink")
			}
			switch mode {
			case "exclude":
				delete(members, port)
			case "untagged":
				members[port] = strconv.Itoa(port)
			case "tagged":
				members[port] = strconv.Itoa(port) + "t"
			}
		}
		after := make([]string, 0, len(members))
		for _, port := range members {
			after = append(after, port)
		}
		sort.Strings(after)
		value := strings.Join(after, " ")
		if baseline != value && saved == "" {
			ops = append(ops, Op{Key: k + ".uow_profile_base", Value: baseline})
		}
		switch {
		case baseline == value && saved != "":
			ops = append(ops, Op{Key: k + ".uow_profile_base", Del: true}, Op{Key: k + ".uow_profile_last", Del: true})
		case baseline != value && cur[k+".uow_profile_last"] != value:
			ops = append(ops, Op{Key: k + ".uow_profile_last", Value: value})
		}
		if before == value {
			continue
		}
		if value == "" {
			return nil, fmt.Errorf("port profile would empty a local VLAN")
		}
		if _, existing := cur[k]; existing {
			ops = append(ops, Op{Key: k + ".ports", Old: cur[k+".ports"], Value: value})
		} else {
			for i := range ops {
				if ops[i].Key == k+".ports" {
					ops[i].Value = value
				}
			}
		}
	}
	if !nativeOK || !enabled || len(slots) != len(f.LegacySlots) {
		return nil, fmt.Errorf("management VLAN or hardware table could not be verified")
	}
	return ops, nil
}

func SameSwitchPorts(live, expected string) bool {
	return expected != "" && canonicalSwitchPorts(live) == expected
}

func hasLegacyProfileState(cur UCI) bool {
	for k := range cur {
		if strings.HasPrefix(k, "network.") && strings.HasSuffix(k, ".uow_profile_base") {
			return true
		}
	}
	return false
}

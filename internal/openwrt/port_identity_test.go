// SPDX-License-Identifier: GPL-2.0-or-later

package openwrt

import (
	"fmt"
	"reflect"
	"testing"
)

func TestPortReportPlannerAndLLDPAgreeAcrossCableMoves(t *testing.T) {
	for _, rear := range []int{0, 5} {
		var first map[int]string
		for _, gwPort := range []int{1, 2, 4} {
			s := &Snapshot{RearUplink: rear, MAC: "02:00:00:00:00:01", Gateway: "192.0.2.1",
				ARP: map[string]string{"02:00:00:00:00:fe": "192.0.2.1"},
				FDB: []FDBEntry{{MAC: "02:00:00:00:00:fe", Port: gwPort, Age: 1}},
			}
			for i, name := range []string{"lan1", "lan2", "wan"} {
				port := []int{1, 2, 4}[i]
				s.Ports = append(s.Ports, Port{Name: name, MAC: fmt.Sprintf("02:00:00:00:00:%02x", i+1), Up: true, Speed: 1000, BridgePort: port})
				s.LLDP = append(s.LLDP, LLDPNeighbor{Port: name, ChassisID: "02:00:00:00:01:01", PortID: "1"})
			}
			fields := s.Fields(nil, CfgInfo{}, nil)
			report := map[int]string{}
			uplinks := 0
			for _, row := range fields["port_table"].([]map[string]any) {
				report[row["port_idx"].(int)] = row["ifname"].(string)
				if row["is_uplink"].(bool) {
					uplinks++
				}
			}
			if uplinks != 1 {
				t.Fatalf("uplinks=%d", uplinks)
			}
			for idx, name := range s.DownlinkPorts() {
				if report[idx] != name {
					t.Fatalf("rear=%d gateway=%d port=%d report=%s planner=%s", rear, gwPort, idx, report[idx], name)
				}
			}
			for _, row := range fields["lldp_table"].([]map[string]any) {
				if report[row["local_port_idx"].(int)] != row["local_port_name"] {
					t.Fatalf("LLDP/report disagree: %+v", row)
				}
			}
			if first == nil {
				first = report
			} else if !reflect.DeepEqual(first, report) {
				t.Fatalf("port identity changed across cable move: %v -> %v", first, report)
			}
		}
	}
}

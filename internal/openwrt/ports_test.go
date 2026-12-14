// SPDX-License-Identifier: GPL-2.0-or-later

package openwrt

import (
	"reflect"
	"testing"
	"time"
)

func TestLinkModes(t *testing.T) {
	for _, tc := range []struct {
		name, modes, media string
		caps               int
	}{
		{"gigabit", "Supported link modes: 10baseT/Half 10baseT/Full 100baseT/Half 100baseT/Full 1000baseT/Full", "GE", 1048623},
		{"flex", "Supported link modes: 10baseT/Half 10baseT/Full 100baseT/Half 100baseT/Full 1000baseT/Full 2500baseT/Full", "2P5GE", 1048687},
		{"askey uplink", "Supported link modes: 100baseT/Full 1000baseT/Full 2500baseT/Full 5000baseT/Full 10000baseT/Full", "10GE", 1049064},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caps, media := parseLinkModes([]byte(tc.modes))
			if caps != tc.caps || media != tc.media {
				t.Fatalf("parseLinkModes = %d %s, want %d %s", caps, media, tc.caps, tc.media)
			}
		})
	}
}

func TestFrequencyPower(t *testing.T) {
	if got := parseFrequencyPower([]byte("\t* 6055.0 MHz [21] (30.0 dBm)\n")); got != 30 {
		t.Fatalf("6 GHz frequency power = %d, want 30", got)
	}
}

func TestNoEnabledBSSIsHidden(t *testing.T) {
	status := []byte(`{"radio0":{"disabled":false,"config":{"band":"6g","channel":"21","htmode":"EHT160"},"interfaces":[{"ifname":"wifi6g"}]},"radio2":{"disabled":false,"config":{"band":"2g","channel":"1","htmode":"EHT20"},"interfaces":[]}}`)
	devs := parseWirelessStatus(status)
	if len(devs) != 1 || devs[0].Section != "radio0" {
		t.Fatalf("active devices = %+v, want radio0 only", devs)
	}
}

func TestParseFDB(t *testing.T) {
	got := parseFDB([]byte("aabbccddeeff 2 0 1234 0\n085566770001 1 1 0 0\n112233445566 3 0 5 1\nbad line\n"))
	want := []FDBEntry{
		{MAC: "aa:bb:cc:dd:ee:ff", Port: 2, Age: 12},
		{MAC: "08:55:66:77:00:01", Port: 1, Local: true},
		{MAC: "11:22:33:44:55:66", Port: 259},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseFDB = %+v, want %+v", got, want)
	}
}

func TestParseBridgePort(t *testing.T) {
	out := `=== board
{"hostname":"ap","model":"m","release":{"description":"OpenWrt"}}
=== port lan1
mac=08:55:66:77:00:01
speed=1000
duplex=full
oper=up
brport=0x3
=== fdb
aabbccddeeff 3 0 200 0
`
	s, err := Parse([]byte(out), time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Ports) != 1 || s.Ports[0].BridgePort != 3 {
		t.Fatalf("ports = %+v", s.Ports)
	}
	if len(s.FDB) != 1 || s.FDB[0].Port != 3 || s.FDB[0].Age != 2 {
		t.Errorf("fdb = %+v", s.FDB)
	}
}

// A cable from the switch in the WAN port and a wired client in lan1: the
// gateway's MAC picks wan as the uplink, and lan1 carries the client.
func TestPortTableWiredClients(t *testing.T) {
	s := &Snapshot{
		MAC: "08:55:66:77:00:01", Gateway: "192.168.1.1",
		ARP: map[string]string{"40:11:22:33:44:01": "192.168.1.1"},
		Ports: []Port{
			{Name: "lan1", MAC: "08:55:66:77:00:01", Up: true, Speed: 1000, BridgePort: 1},
			{Name: "lan2", MAC: "08:55:66:77:00:01", BridgePort: 2},
			{Name: "wan", MAC: "08:55:66:77:00:04", Up: true, Speed: 1000, BridgePort: 4},
		},
		FDB: []FDBEntry{
			{MAC: "40:11:22:33:44:01", Port: 4, Age: 1},
			{MAC: "08:55:66:77:00:01", Port: 1, Local: true},
			{MAC: "aa:bb:cc:dd:ee:01", Port: 1, Age: 30},
			{MAC: "aa:bb:cc:dd:ee:01", Port: 1, Age: 3},
			{MAC: "aa:bb:cc:dd:ee:02", Port: 4, Age: 5},
		},
	}
	rows, _ := s.Fields(nil, CfgInfo{}, nil)["port_table"].([]map[string]any)
	if len(rows) != 3 || rows[0]["ifname"] != "wan" || rows[0]["is_uplink"] != true {
		t.Fatalf("port_table = %v", rows)
	}
	if _, ok := rows[0]["mac_table"]; ok {
		t.Errorf("the uplink port must not carry a mac_table: %v", rows[0])
	}
	want := []map[string]any{{"mac": "aa:bb:cc:dd:ee:01", "age": int64(3), "vlan": 1, "static": false}}
	if rows[1]["ifname"] != "lan1" || !reflect.DeepEqual(rows[1]["mac_table"], want) {
		t.Errorf("lan1 = %v, want mac_table %v", rows[1], want)
	}
	if mt, ok := rows[2]["mac_table"].([]map[string]any); rows[2]["ifname"] != "lan2" || !ok || len(mt) != 0 {
		t.Errorf("lan2 = %v, want an empty mac_table", rows[2])
	}
}

// An in-wall model: front ports from 1, the uplink jack as port 5.
func TestPortTableRearUplink(t *testing.T) {
	s := &Snapshot{RearUplink: 5, UplinkName: "wan", Ports: []Port{
		{Name: "lan1", MAC: "08:55:66:77:00:01", Up: true, BridgePort: 1},
		{Name: "lan2", MAC: "08:55:66:77:00:01", BridgePort: 2},
		{Name: "wan", MAC: "08:55:66:77:00:04", Up: true, BridgePort: 4},
	}}
	rows, _ := s.Fields(nil, CfgInfo{}, nil)["port_table"].([]map[string]any)
	var got []any
	for _, r := range rows {
		got = append(got, r["port_idx"], r["name"], r["ifname"], r["is_uplink"])
	}
	want := []any{1, "Port 1", "lan1", false, 2, "Port 2", "lan2", false, 5, "PoE In + Data", "wan", true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("port_table = %v, want %v", got, want)
	}
	// AC-IW (uplink port 3) on an AP with three LAN ports: lan3 goes after it.
	s.RearUplink = 3
	s.Ports = append(s.Ports, Port{Name: "lan3", MAC: "08:55:66:77:00:01", BridgePort: 3})
	rows, _ = s.Fields(nil, CfgInfo{}, nil)["port_table"].([]map[string]any)
	got = nil
	for _, r := range rows {
		got = append(got, r["port_idx"], r["ifname"])
	}
	if want := []any{1, "lan1", 2, "lan2", 3, "wan", 4, "lan3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("AC-IW port_table = %v, want %v", got, want)
	}
	s.RearUplink = 0
	rows, _ = s.Fields(nil, CfgInfo{}, nil)["port_table"].([]map[string]any)
	if rows[0]["port_idx"] != 1 || rows[0]["name"] != "Main" || rows[0]["ifname"] != "wan" {
		t.Errorf("without RearUplink the uplink stays port 1 Main: %v", rows[0])
	}
}

// -uplink-port wins over the gateway's FDB entry.
func TestUplinkPortForced(t *testing.T) {
	s := &Snapshot{
		Gateway: "192.168.1.1", ARP: map[string]string{"40:11:22:33:44:01": "192.168.1.1"},
		Ports: []Port{{Name: "lan1", Up: true, BridgePort: 1}, {Name: "wan", Up: true, BridgePort: 4}},
		FDB:   []FDBEntry{{MAC: "40:11:22:33:44:01", Port: 1}},
	}
	if p := s.uplinkPort(); p == nil || p.Name != "lan1" {
		t.Fatalf("uplinkPort = %+v, want lan1 (gateway)", p)
	}
	s.UplinkName = "wan"
	if p := s.uplinkPort(); p == nil || p.Name != "wan" {
		t.Errorf("uplinkPort = %+v, want wan (forced)", p)
	}
}

func TestSharedUplinkKeepsGatewayLLDP(t *testing.T) {
	s := &Snapshot{
		Gateway: "192.0.2.1", UplinkName: "wan",
		Ports: []Port{{Name: "wan", MAC: "02:00:00:00:00:01", Up: true}, {Name: "lan1", MAC: "02:00:00:00:00:02", Up: true}},
		LLDP: []LLDPNeighbor{
			{Port: "wan", ChassisID: "02:00:00:00:00:10", MgmtIPs: []string{"192.0.2.8"}},
			{Port: "wan", ChassisID: "02:00:00:00:00:11", MgmtIPs: []string{"192.0.2.1"}},
			{Port: "lan1", ChassisID: "02:00:00:00:00:12", MgmtIPs: []string{"192.0.2.9"}},
		},
	}
	rows, ok := s.Fields(nil, CfgInfo{}, nil)["lldp_table"].([]map[string]any)
	if !ok || len(rows) != 2 || rows[0]["chassis_id"] != "02:00:00:00:00:11" || rows[1]["chassis_id"] != "02:00:00:00:00:12" {
		t.Fatalf("lldp_table = %v", rows)
	}
}

// Without the gateway in the FDB the old rule stays: an up "lan" port first.
func TestUplinkPortFallback(t *testing.T) {
	s := &Snapshot{Gateway: "192.168.1.1", Ports: []Port{
		{Name: "wan", Up: true, BridgePort: 4},
		{Name: "lan1", Up: true, BridgePort: 1},
	}}
	if p := s.uplinkPort(); p == nil || p.Name != "lan1" {
		t.Errorf("uplinkPort = %+v, want lan1", p)
	}
}

// SPDX-License-Identifier: GPL-2.0-or-later

package device

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/auzair/unifi-openwrt-sbe1v1k/internal/openwrt"
)

// Check the actual serialized report. Testing Snapshot.Fields alone misses
// overwrites made when the session adds its adopted-device fields.
func TestAdoptedOpenWrtTelemetry(t *testing.T) {
	const reading = `=== board
{"model":"test AP"}
=== info
{"load":[32768,16384,0],"memory":{"total":2147483648,"free":1073741824,"buffered":4096,"cached":8192}}
=== iface wifi5g wl0
{"ssid":"example","mode":"Master","frequency":5180,"channel":36,"htmode":"EHT80","hwmodes":["ax","be"],"txpower":18}
=== assoc wifi5g
{"results":[]}
=== iface wifi6g wl0
{"ssid":"example","mode":"Master","frequency":6055,"channel":21,"htmode":"EHT160","hwmodes":["ax","be"],"txpower":19}
=== ant wifi6g
Available Antennas: TX 0xf RX 0xf
=== txpw wifi6g
{"results":[{"dbm":255}]}
=== freqpower wifi6g
* 6055.0 MHz [21] (30.0 dBm)
=== assoc wifi6g
{"results":[{"mac":"02:00:00:00:00:11","signal":-48,"authorized":true}]}
=== wstatus
{"radio0":{"config":{"band":"6g"},"interfaces":[{"ifname":"wifi6g"}]},
 "radio1":{"config":{"band":"5g"},"interfaces":[{"ifname":"wifi5g"}]},
 "radio2":{"config":{"band":"2g"},"interfaces":[]}}
`
	now := time.Now()
	snap, err := openwrt.Parse([]byte(reading), now)
	if err != nil {
		t.Fatal(err)
	}
	x := newSession(t)
	x.S.Adopted = true
	x.Dev.Model = "U7PRO"
	x.Extra = func() map[string]any {
		return snap.Fields(nil, openwrt.CfgInfo{}, nil)
	}
	raw, err := x.Payload(now)
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		System map[string]any   `json:"sys_stats"`
		Radios []map[string]any `json:"radio_table"`
		Stats  []map[string]any `json:"radio_table_stats"`
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	if report.System["mem_total"] != 2147483648.0 || report.System["loadavg_1"] != "0.50" {
		t.Errorf("wrong OpenWrt system readings: %v", report.System)
	}
	if len(report.Radios) != 2 || len(report.Stats) != 2 {
		t.Fatalf("want two active radios, got %d radios and %d statistics rows", len(report.Radios), len(report.Stats))
	}
	for i, band := range []string{"na", "6e"} {
		r, s := report.Radios[i], report.Stats[i]
		if r["radio"] != band || s["radio"] != band || r["name"] != s["name"] ||
			r["channel"] != s["channel"] || r["tx_power"] != s["tx_power"] {
			t.Errorf("inconsistent %s radio and stats: %v %v", band, r, s)
		}
	}
	r, s := report.Radios[1], report.Stats[1]
	if r["is_11be"] != true || r["nss"] != 4.0 || r["max_txpower"] != 30.0 ||
		s["channel"] != 21.0 || s["tx_power"] != 19.0 || s["num_sta"] != 1.0 {
		t.Errorf("wrong 6 GHz readings: %v %v", r, s)
	}
}

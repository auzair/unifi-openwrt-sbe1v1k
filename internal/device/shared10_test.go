// SPDX-License-Identifier: GPL-2.0-or-later
package device

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/auzair/unifi-openwrt-sbe1v1k/internal/inform"
	"github.com/auzair/unifi-openwrt-sbe1v1k/internal/openwrt"
)

func TestShared10Inform(t *testing.T) {
	const raw = `=== board
{"model":"Askey SBE1V1K"}
=== info
{"uptime":1842,"memory":{"total":2072018944,"free":400000000,"buffered":30000000,"cached":600000000}}
=== iface wifi5g wl0
{"frequency":5600,"channel":120,"htmode":"EHT160","txpower":20,"noise":-100,"mode":"Master","ssid":"test"}
=== assoc wifi5g
{"results":[{"mac":"02:00:00:00:00:03","authorized":true,"signal":-53}]}
=== survey wifi5g
frequency: 5600 MHz [in use]
channel active time: 1030 ms
channel busy time: 270 ms
frequency: 6535 MHz [in use]
channel active time: 4020 ms
channel busy time: 105 ms
=== iface wifi6g wl0
{"frequency":6535,"channel":117,"htmode":"EHT320","txpower":18,"noise":-107,"mode":"Master","ssid":"test"}
=== assoc wifi6g
{"results":[]}
=== survey wifi6g
frequency: 6535.0 MHz [in use]
channel active time: 4020 ms
channel busy time: 105 ms
frequency: 5600 MHz [in use]
channel active time: 1030 ms
channel busy time: 270 ms
=== wstatus
{"radio1":{"config":{"band":"5g"},"interfaces":[{"ifname":"wifi5g"}]},"radio0":{"config":{"band":"6g"},"interfaces":[{"ifname":"wifi6g"}]},"radio2":{"disabled":true,"config":{"band":"2g"}}}
`
	x := newSession(t)
	x.S.Adopted = true
	x.S.GCM = true
	now := time.Unix(1800000000, 0)
	x.Boot = now.Add(-1842 * time.Second)
	wire := func() map[string]any {
		t.Helper()
		b, err := x.Payload(now)
		if err != nil {
			t.Fatal(err)
		}
		pkt, err := inform.Encode(x.Dev.MAC, x.S.Key, x.Cipher(), b, nil)
		if err != nil {
			t.Fatal(err)
		}
		_, body, err := inform.Decode(pkt, x.S.Key)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(body, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	sim := wire()
	if sim["sys_stats"].(map[string]any)["mem_total"] != 129130496.0 {
		t.Error("simulator fixture missing")
	}
	x.Extra = func() map[string]any { return nil }
	missing := wire()
	for _, key := range []string{"sys_stats", "radio_table_stats", "radio_table"} {
		if _, ok := missing[key]; ok {
			t.Errorf("partial collector leaked %s", key)
		}
	}
	parse := func() *openwrt.Snapshot {
		s, err := openwrt.Parse([]byte(raw), now)
		if err != nil || len(s.Radios) != 2 {
			t.Fatalf("fixture parse: %v", err)
		}
		return s
	}
	s, prev := parse(), parse()
	for i := range prev.Radios {
		r := &prev.Radios[i]
		if r.Band == "na" {
			r.Survey.Active = 30
			r.Survey.Busy = 20
		} else {
			r.Survey.Active = 3020
			r.Survey.Busy = 5
		}
	}
	x.Extra = func() map[string]any { return s.Fields(prev, openwrt.CfgInfo{}, nil) }
	m := wire()
	mem := m["sys_stats"].(map[string]any)
	if mem["mem_total"] != 2072018944.0 || mem["mem_used"] != 1042018944.0 || mem["mem_buffer"] != 30000000.0 {
		t.Error("adopted memory mismatch")
	}
	for _, key := range []string{"radio_table", "radio_table_stats"} {
		rows := m[key].([]any)
		if len(rows) != 2 {
			t.Fatalf("%s count %d", key, len(rows))
		}
		want := map[string]float64{"na": 25, "6e": 10}
		for _, entry := range rows {
			row := entry.(map[string]any)
			band := row["radio"].(string)
			cu := row["cu_total"]
			if key == "radio_table" {
				cu = row["athstats"].(map[string]any)["cu_total"]
				if row["ht"] != map[string]string{"na": "160", "6e": "320"}[band] {
					t.Errorf("%s ht=%v", band, row["ht"])
				}
			} else if row["num_sta"] != map[string]float64{"na": 1, "6e": 0}[band] {
				t.Errorf("%s station count %v", band, row["num_sta"])
			}
			if expected, ok := want[band]; !ok || cu != expected {
				t.Errorf("%s %s cu=%v want %v", key, band, cu, expected)
			}
			delete(want, band)
		}
	}
	// Without UCI section names, disambiguate the shared phy by band.
	for i := range prev.Radios {
		prev.Radios[i].Section, s.Radios[i].Section = "", ""
	}
	for _, e := range wire()["radio_table_stats"].([]any) {
		row := e.(map[string]any)
		if row["cu_total"] != map[string]float64{"na": 25, "6e": 10}[row["radio"].(string)] {
			t.Error("incorrect survey fallback on shared phy")
		}
	}
	for i := range prev.Radios {
		prev.Radios[i].Channel++
	}
	for _, e := range wire()["radio_table_stats"].([]any) {
		if e.(map[string]any)["cu_total"] != 0.0 {
			t.Error("cross-channel delta")
		}
	}
}

func TestShared10MissingMemory(t *testing.T) {
	for _, info := range []string{
		`{`,
		`{"memory":{"total":4096}}`,
		`{"memory":{"total":4096,"free":4096,"buffered":10,"cached":0}}`,
		`{"memory":{"total":4096,"free":-1,"buffered":10,"cached":0}}`,
	} {
		now := time.Unix(1800000000, 0)
		s, err := openwrt.Parse([]byte("=== board\n{}\n=== info\n"+info+"\n"), now)
		if err != nil {
			t.Fatal(err)
		}
		x := newSession(t)
		x.S.Adopted = true
		x.Extra = func() map[string]any { return s.Fields(nil, openwrt.CfgInfo{}, nil) }
		body, err := x.Payload(now)
		var m map[string]any
		if err != nil || json.Unmarshal(body, &m) != nil {
			t.Fatal("missing payload")
		}
		for _, key := range []string{"sys_stats", "system-stats"} {
			stats, _ := m[key].(map[string]any)
			for _, field := range []string{"mem", "mem_total", "mem_used", "mem_buffer"} {
				if _, ok := stats[field]; ok {
					t.Errorf("invalid memory in %s.%s", key, field)
				}
			}
		}
	}
}

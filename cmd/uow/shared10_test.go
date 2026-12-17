// SPDX-License-Identifier: GPL-2.0-or-later

package main

import (
	"encoding/hex"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/auzair/unifi-openwrt-sbe1v1k/internal/device"
	"github.com/auzair/unifi-openwrt-sbe1v1k/internal/openwrt"
)

// Inspect only the decoder's decisions. Never dispatch these actions.
func TestShared10PreviewReplies(t *testing.T) {
	if managementBuild || (runMode{}).validate() != nil || (runMode{apply: true}).validate() == nil {
		t.Fatal("expected main with preview only")
	}
	for _, tc := range []struct {
		cmd  string
		want []string
	}{
		{"restart", []string{"reboot"}},
		{"scan", []string{"scan"}},
		{"spectrum-scan", []string{"spectrum-scan"}},
		{"locate", []string{"locate:on"}},
		{"upgrade", nil},
		{"setdefault", nil},
	} {
		t.Run(tc.cmd, func(t *testing.T) {
			x := &device.Session{StateDir: t.TempDir()}
			x.S.Adopted = true
			raw, err := json.Marshal(map[string]string{"_type": "cmd", "cmd": tc.cmd})
			if err != nil {
				t.Fatal(err)
			}
			o, err := x.Handle(raw, time.Unix(1800000000, 0))
			if err != nil || !slices.Equal(o.Actions, tc.want) || o.Reset != (tc.cmd == "setdefault") {
				t.Fatalf("actions=%q reset=%t err=%v", o.Actions, o.Reset, err)
			}
		})
	}
}

// Exercise publication with real candidates and no AP client. Any
// attempted call to hostapd in the default mode fails this test.
func TestShared10DefaultNeighbors(t *testing.T) {
	s := &openwrt.Snapshot{Radios: []openwrt.Radio{
		{Band: "na", Channel: 36, VAPs: []openwrt.Radio{{Mode: "Master", Iface: "test5", SSID: "Example", BSSID: "02:00:00:00:00:05"}}},
		{Band: "6e", Channel: 117, VAPs: []openwrt.Radio{{Mode: "Master", Iface: "test6", SSID: "Example", BSSID: "02:00:00:00:00:06"}}},
	}}
	sc := scanner{snap: s, results: map[string]openwrt.ScanResult{"na": {Band: "na"}}}
	sc.syncRRM(nil)
	sc.rrmSoon()
	sc.results["6e"] = openwrt.ScanResult{Band: "6e", Time: time.Now(), BSS: openwrt.ParseScan("BSS 02:00:00:00:00:07\n\tfreq: 6535\n\tSSID: Other\n")}
	sc.syncRRM(nil)
	rows := []map[string]any{{"radio": "6e"}}
	sc.fields(map[string]any{"radio_table": rows}, s, openwrt.CfgInfo{})
	table, _ := rows[0]["scan_table"].([]map[string]any)
	if len(table) != 1 || table[0]["channel"] != 117 || table[0]["band"] != "6e" {
		t.Fatalf("missing scan report with publication disabled: %v", table)
	}
	sc.results["ng"] = openwrt.ScanResult{Band: "ng", BSS: []openwrt.BSS{{Channel: 1}}}
	sc.results["6e"] = openwrt.ScanResult{Band: "6e", BSS: []openwrt.BSS{{Channel: 1}, {Channel: 1}}}
	if sc.bssPerChannel("2g")[1] != 1 || sc.bssPerChannel("6g")[1] != 2 || sc.bssPerChannel("5g")[1] != 0 {
		t.Fatal("channel counts crossed bands")
	}
}

// Check the active channel against scan, spectrum and neighbor reports.
func TestShared10SixGHz(t *testing.T) {
	for _, tc := range []struct {
		band string
		freq int
		ch   int
		raw  string
	}{
		{"na", 5180, 36, "BSS 02:00:00:00:00:05\n\tfreq: 5180\n\tSSID: Example\n"},
		{"6e", 6535, 117, "BSS 02:00:00:00:00:06\n\tfreq: 6535\n\tSSID: Example\n"},
	} {
		t.Run(tc.band, func(t *testing.T) {
			bss := openwrt.ParseScan(tc.raw)
			if len(bss) != 1 || bss[0].Freq != tc.freq {
				t.Fatal("invalid scan fixture")
			}
			if bss[0].Channel != tc.ch {
				t.Errorf("scan channel=%d want %d", bss[0].Channel, tc.ch)
			}
			rows := openwrt.Spectrum([]openwrt.ChanSurvey{{Freq: tc.freq, Active: 100, Busy: 20}}, tc.band)
			if len(rows) != 1 || rows[0].Channel != tc.ch {
				t.Errorf("spectrum rows=%d want channel %d", len(rows), tc.ch)
			}
			if tc.band == "6e" {
				mixed := openwrt.Spectrum([]openwrt.ChanSurvey{
					{Freq: 5180, Active: 40, Busy: 5},
					{Freq: tc.freq, Active: 100, Busy: 20},
				}, tc.band)
				var centers []int
				for _, row := range mixed {
					centers = append(centers, row.CenterFreq)
				}
				if !slices.Equal(centers, []int{tc.freq}) {
					t.Errorf("shared survey 6e centers=%v want [%d]", centers, tc.freq)
				}
			}
			v := openwrt.Radio{Mode: "Master", Iface: "other", SSID: "Example", BSSID: bss[0].BSSID}
			s := &openwrt.Snapshot{Radios: []openwrt.Radio{{Band: tc.band, Channel: tc.ch, VAPs: []openwrt.Radio{v}}}}
			nb := openwrt.OwnOtherBands(s, v.SSID, "source")
			if len(nb) != 1 {
				t.Fatal("missing paired BSS")
			}
			el, err := openwrt.NeighborElement(nb[0])
			buf, decodeErr := hex.DecodeString(el)
			if err != nil || decodeErr != nil || len(buf) != 13 {
				t.Fatal("invalid neighbor element")
			}
			want := map[string]string{"6e": "020000000006af40000083750e", "na": "020000000005af180000732409"}
			if el != want[tc.band] {
				t.Errorf("neighbor element=%s want %s", el, want[tc.band])
			}
			if nb[0].Freq != tc.freq {
				t.Errorf("neighbor frequency=%d want %d (class=%d channel=%d PHY=%d)", nb[0].Freq, tc.freq, buf[10], buf[11], buf[12])
			}
		})
	}
}

func TestShared10SpectrumAge(t *testing.T) {
	sc := scanner{results: map[string]openwrt.ScanResult{}}
	now := time.Now()
	sc.record(openwrt.ScanResult{Band: "6e", Time: now.Add(-time.Minute), Spectrum: []openwrt.SpectrumEntry{{Channel: 117, Width: 20, CenterFreq: 6535}}})
	sc.record(openwrt.ScanResult{Band: "6e", Time: now})
	rows := []map[string]any{{"radio": "6e"}}
	sc.fields(map[string]any{"radio_table": rows}, &openwrt.Snapshot{}, openwrt.CfgInfo{})
	if age, ok := rows[0]["spectrum_table_time"].(int); !ok || age < 60 || age > 65 {
		t.Fatalf("cached survey age was reset: %v", rows)
	}
}

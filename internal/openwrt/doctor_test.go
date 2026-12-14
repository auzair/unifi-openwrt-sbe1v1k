// SPDX-License-Identifier: GPL-2.0-or-later

package openwrt

import (
	"strings"
	"testing"
)

func TestDoctorReport(t *testing.T) {
	s := &Snapshot{Model: "test AP", Release: "OpenWrt test", IP: "192.0.2.2",
		MAC: "02:00:00:00:00:01", Radios: []Radio{{Section: "radio0", Band: "ng", NSS: 3, Width: 20}},
		Ports: []Port{{Name: "lan1", MAC: "02:00:00:00:00:01", Up: true, Speed: 1000}}}
	report := doctorReport(s, "swconfig=yes\nsensor=ath10k/temp1_input:29000\n", "11r")
	for _, want := range []string{"test AP", "lan1: up=true speed=1000", "802.11k=false", "802.11r=true", "legacy switch", "no default gateway", "29000"} {
		if !strings.Contains(report, want) {
			t.Errorf("missing %q in report", want)
		}
	}
	for _, private := range []string{s.IP, s.MAC} {
		if strings.Contains(report, private) {
			t.Errorf("report contains private address")
		}
	}
}

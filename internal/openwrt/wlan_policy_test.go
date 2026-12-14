// SPDX-License-Identifier: GPL-2.0-or-later

package openwrt

import (
	"reflect"
	"testing"

	"github.com/auzair/unifi-openwrt-sbe1v1k/internal/translate"
)

func TestWLANPoliciesWithReusedVAPNames(t *testing.T) {
	cfg := `wireless.1.ssid=TestGuest
wireless.1.parent=wifi0
wireless.1.devname=wifi1
aaa.1.devname=wifi1
aaa.1.is_guest=true
wireless.2.ssid=TestPrivate
wireless.2.parent=wifi1
wireless.2.devname=wifi1
aaa.2.devname=wifi1
wireless.3.ssid=TestGuest
wireless.3.parent=wifi1
wireless.3.devname=wifi2
aaa.3.devname=wifi2
aaa.3.is_guest=true
`
	s := Snapshot{Radios: []Radio{
		{VAPs: []Radio{{Iface: "phy1-ap0", SSID: "TestGuest", Mode: "Master"}}},
		{VAPs: []Radio{{Iface: "phy0-ap1", SSID: "TestPrivate", Mode: "Master"}, {Iface: "phy0-ap0", SSID: "TestGuest", Mode: "Master"}, {Iface: "phy0-sta0", SSID: "TestGuest", Mode: "Client"}}},
	}}
	info := InfoFromCfg(cfg)
	g := translate.GuestPolicy(translate.ParseCfg(cfg))
	var guest []string
	byWLAN := s.APInterfacesByWLAN()
	for _, key := range g.WLANs {
		guest = append(guest, byWLAN[key])
	}
	if want := []string{"phy1-ap0", "phy0-ap0"}; !reflect.DeepEqual(guest, want) {
		t.Fatalf("guest interfaces: %v, want %v", guest, want)
	}
	if info.GuestWLAN[translate.WLANKey{SSID: "TestPrivate", Radio: "wifi1"}] {
		t.Fatal("private WLAN reported as guest")
	}
	limits, skipped := s.ResolveLimits(info, []translate.VAPLimit{
		{Devname: "wifi1", DownKbps: 10000}, {Devname: "wifi1", DownKbps: 100000},
		{Devname: "wifi2", DownKbps: 100000, UpKbps: 10000},
	})
	if want := []IfLimit{{Ifname: "phy0-ap0", DownKbps: 100000, UpKbps: 10000}}; !reflect.DeepEqual(limits, want) || skipped != 2 {
		t.Fatalf("limits: %v, skipped %d, want %v and two skipped", limits, skipped, want)
	}
	limits, skipped = s.ResolveLimits(info, []translate.VAPLimit{
		{Devname: "wifi2", DownKbps: 10000}, {Devname: "wifi2", DownKbps: 100000},
	})
	if len(limits) != 0 || skipped != 2 {
		t.Fatalf("conflicting limits: %v, skipped %d", limits, skipped)
	}
	limits, skipped = (&Snapshot{}).ResolveLimits(info, []translate.VAPLimit{
		{Devname: "wifi2", DownKbps: 10000},
	})
	if len(limits) != 0 || skipped != 1 {
		t.Fatalf("missing live interface: %v, skipped %d", limits, skipped)
	}
}

func TestQoSWithCorroboratedIDs(t *testing.T) {
	cfg := translate.ParseCfg(`qos.status=enabled
wireless.1.devname=wifi1
wireless.1.parent=wifi0
wireless.1.ssid=TestIoT
wireless.1.id=3
wireless.2.devname=wifi1
wireless.2.parent=wifi1
wireless.2.ssid=TestGuest
wireless.2.id=4
qos.vap.1.id=3
qos.vap.1.devname=wifi1
qos.vap.1.dwnlink.maxspeed=10000
qos.vap.2.id=4
qos.vap.2.devname=wifi1
qos.vap.2.dwnlink.maxspeed=100000`)
	s := Snapshot{Radios: []Radio{
		{VAPs: []Radio{{Iface: "ap-a", SSID: "TestIoT", Mode: "Master"}}},
		{VAPs: []Radio{{Iface: "ap-b", SSID: "TestGuest", Mode: "Master"}}},
	}}
	got, skipped := s.ResolveLimits(CfgInfo{}, translate.QoSLimits(cfg))
	if skipped != 0 || !reflect.DeepEqual(got, []IfLimit{{"ap-a", 10000, 0}, {"ap-b", 100000, 0}}) {
		t.Fatalf("limits %v skipped %d", got, skipped)
	}
	cfg["qos.vap.1.id"] = "4"
	got, skipped = s.ResolveLimits(CfgInfo{}, translate.QoSLimits(cfg))
	if len(got) != 0 || skipped != 2 {
		t.Fatalf("mismatched row identity: %v skipped %d", got, skipped)
	}
}

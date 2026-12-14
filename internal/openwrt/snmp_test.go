// SPDX-License-Identifier: GPL-2.0-or-later

package openwrt

import (
	"strings"
	"testing"
)

func TestSNMPConfig(t *testing.T) {
	if c, err := SNMPConfig(map[string]string{}); c != "" || err != nil {
		t.Fatalf("off: %q %v", c, err)
	}
	c, err := SNMPConfig(map[string]string{"snmp.status": "enabled", "snmp.version": "all",
		"snmp.community": "s3cret", "snmp.location": "hall\nway", "snmp.contact": "me",
		"snmp.user.1.name": "mon", "snmp.user.1.password": "longenough"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"rocommunity s3cret default", "sysLocation hall way", "sysContact me",
		`createUser mon SHA "longenough" AES "longenough"`, "rouser mon priv"} {
		if !strings.Contains(c, want) {
			t.Errorf("missing %q in\n%s", want, c)
		}
	}
	c, _ = SNMPConfig(map[string]string{"snmp.status": "enabled", "snmp.version": "3"})
	if c != "" {
		t.Errorf("v3 without a user must be off:\n%s", c)
	}
	if _, err := SNMPConfig(map[string]string{"snmp.status": "enabled", "snmp.version": "1_2c", "snmp.community": `bad"q`}); err == nil {
		t.Error("a quote in the community must be refused")
	}
}

func TestSNMPConfigBound(t *testing.T) {
	cfg := map[string]string{"snmp.status": "enabled", "snmp.version": "1_2c", "snmp.community": "test-community"}
	conf, err := SNMPConfigBound(cfg, "192.0.2.10")
	if err != nil || !strings.Contains(conf, "agentaddress udp:192.0.2.10:161") || strings.Contains(conf, "udp6:161") {
		t.Fatalf("bound config: %q, %v", conf, err)
	}
	for _, addr := range []string{"", "0.0.0.0", "127.0.0.1", "invalid"} {
		if _, err := SNMPConfigBound(cfg, addr); err == nil {
			t.Errorf("accepted address %q", addr)
		}
	}
	for _, community := range []string{""} {
		cfg["snmp.community"] = community
		if _, err := SNMPConfigBound(cfg, "192.0.2.10"); err == nil {
			t.Errorf("accepted default community %q", community)
		}
	}
	cfg["snmp.community"] = "public"
	if conf, err := SNMPConfigBound(cfg, "192.0.2.10"); err != nil || !strings.Contains(conf, "rocommunity public default") {
		t.Fatalf("explicit public community refused: %v", err)
	}
}

func TestSNMPTemperature(t *testing.T) {
	if SNMPTemperature("") != "" {
		t.Fatal("extension enabled while SNMP is disabled")
	}
	if got := SNMPTemperature("agentaddress udp:192.0.2.10:161\n"); !strings.Contains(got, "extend uowTemperature /usr/bin/uow -temperature\n") {
		t.Fatal("temperature extension missing")
	}
}

package translate

import "testing"

func TestMeshDownlink(t *testing.T) {
	cfg := Cfg{"mesh.status": "enabled", "mesh.essid": "vwire-test",
		"w.ssid": "vwire-test", "w.status": "enabled", "w.wds": "enabled",
		"a.wpa.psk": "test-key-123", "a.wpa.key.1.mgmt": "WPA-PSK"}
	section, settings := meshDownlink(cfg, "w.", "a.", "radio0", "5g", true)
	if section != "unifi_mesh_parent_radio0" || settings["hidden"] != "1" || settings["wds"] != "1" ||
		settings["network"] != "lan" || settings["encryption"] != "psk2+ccmp" {
		t.Fatal("expected secured and hidden WDS downlink on LAN")
	}
	for _, tc := range []struct{ key, value string }{
		{"mesh.status", "disabled"}, {"w.wds", "disabled"}, {"a.wpa.psk", "short"},
		{"a.wpa.key.1.mgmt", "SAE"}, {"w.ssid", "unrelated"},
	} {
		old := cfg[tc.key]
		cfg[tc.key] = tc.value
		if _, settings := meshDownlink(cfg, "w.", "a.", "radio0", "5g", true); settings != nil {
			t.Errorf("unexpected mesh downlink when %s changes", tc.key)
		}
		cfg[tc.key] = old
	}
}

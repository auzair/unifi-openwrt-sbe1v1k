// SPDX-License-Identifier: GPL-2.0-or-later

package translate

import "encoding/hex"

func meshDownlink(cfg Cfg, w, a, radio, band string, enabled bool) (string, map[string]string) {
	ssid, key := cfg[w+"ssid"], cfg[a+"wpa.psk"]
	if !enabled || radio == "" || band != "5g" || cfg["mesh.status"] != "enabled" ||
		cfg[w+"status"] != "enabled" || cfg[a+"status"] == "disabled" ||
		cfg[w+"wds"] != "enabled" || cfg[w+"vport"] == "enabled" ||
		ssid == "" || ssid != cfg["mesh.essid"] || len(ssid) > 32 {
		return "", nil
	}
	if len(key) == 64 {
		if _, err := hex.DecodeString(key); err != nil {
			return "", nil
		}
	} else if len(key) < 8 || len(key) > 63 {
		return "", nil
	}
	enc, _ := encryption(cfg, a)
	if enc != "psk2+ccmp" && enc != "psk2" {
		return "", nil
	}
	return "unifi_mesh_parent_" + radio, map[string]string{
		"device": radio, "mode": "ap", "network": "lan", "ssid": ssid,
		"hidden": "1", "wds": "1", "disabled": "0", "encryption": "psk2+ccmp", "key": key,
	}
}

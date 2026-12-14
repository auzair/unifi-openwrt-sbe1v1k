// SPDX-License-Identifier: GPL-2.0-or-later

package translate

import "strconv"

// VAPLimit is a per-client rate limit on one VAP (the controller's user
// group limits, system_cfg qos.vap.N ... maxspeed, kbps; 0 = none).
type VAPLimit struct {
	WLAN     WLANKey
	Devname  string
	DownKbps int
	UpKbps   int
}

// QoSLimits reads the VAPs with a maximum speed.
func QoSLimits(cfg Cfg) []VAPLimit {
	if cfg["qos.status"] != "enabled" {
		return nil
	}
	identities := qosWLANs(cfg)
	var out []VAPLimit
	for _, n := range indices(cfg, "qos.vap") {
		p := "qos.vap." + n + "."
		down, _ := strconv.Atoi(cfg[p+"dwnlink.maxspeed"])
		up := 0
		for _, u := range indices(cfg, "qos.vap."+n+".uplink") {
			if v, _ := strconv.Atoi(cfg[p+"uplink."+u+".maxspeed"]); v > 0 && (up == 0 || v < up) {
				up = v
			}
		}
		if (down > 0 || up > 0) && cfg[p+"devname"] != "" {
			out = append(out, VAPLimit{WLAN: identities[n], Devname: cfg[p+"devname"], DownKbps: down, UpKbps: up})
		}
	}
	return out
}

// Corroborate the row layout across the complete QoS table before using a
// same-index wireless row. A VAP name alone is frequently shared by radios.
func qosWLANs(cfg Cfg) map[string]WLANKey {
	type reference struct{ dev, id string }
	wireless := map[reference][]WLANKey{}
	for _, n := range indices(cfg, "wireless") {
		w := "wireless." + n + "."
		k := reference{cfg[w+"devname"], cfg[w+"id"]}
		wireless[k] = append(wireless[k], WLANKey{SSID: cfg[w+"ssid"], Radio: cfg[w+"parent"]})
	}
	out := map[string]WLANKey{}
	for _, n := range indices(cfg, "qos.vap") {
		q := "qos.vap." + n + "."
		w := "wireless." + n + "."
		k := reference{cfg[q+"devname"], cfg[q+"id"]}
		if k.dev == "" || k.id == "" || k.dev != cfg[w+"devname"] || k.id != cfg[w+"id"] {
			return nil
		}
		keys := wireless[k]
		if len(keys) == 1 && keys[0].SSID != "" && keys[0].Radio != "" {
			out[n] = keys[0]
		}
	}
	return out
}

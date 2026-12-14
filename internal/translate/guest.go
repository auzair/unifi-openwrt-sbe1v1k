// SPDX-License-Identifier: GPL-2.0-or-later

package translate

import (
	"net/url"
)

// WLANKey identifies a controller WLAN instance without using its virtual
// interface name, which some controller profiles reuse across SSIDs.
type WLANKey struct{ SSID, Radio string }

// Guest is what the controller wants for guest WLANs: the VAP devnames
// (aaa.N.is_guest) and the address ranges guests may not reach (ipset
// guest_restricted) except PreAllow (ipset guest_pre_allow).
type Guest struct {
	WLANs      []WLANKey
	Restricted []string
	PreAllow   []string
	// captive portal (redirector section): unauthorized guests' web traffic
	// goes to PortalURL; only DHCP, DNS and PortalHost's portal ports pass.
	Portal     bool
	PortalURL  string
	PortalHost string
}

// GuestPolicy reads the guest VAPs and ipsets from system_cfg.
func GuestPolicy(cfg Cfg) Guest {
	var g Guest
	seen := map[WLANKey]bool{}
	for _, n := range indices(cfg, "wireless") {
		w, a := "wireless."+n+".", "aaa."+n+"."
		if cfg[a+"is_guest"] != "true" || cfg[a+"status"] == "disabled" || cfg[w+"status"] == "disabled" ||
			cfg[w+"usage"] == "uplink" || cfg[w+"vwire"] == "enabled" || cfg[w+"vport"] == "enabled" {
			continue
		}
		if d := cfg[a+"devname"]; d != "" && cfg[w+"devname"] != d {
			continue
		}
		ssid := cfg[w+"ssid"]
		if ssid == "" {
			ssid = cfg[a+"ssid"]
		}
		key := WLANKey{SSID: ssid, Radio: cfg[w+"parent"]}
		if key.SSID != "" && key.Radio != "" && !seen[key] {
			seen[key] = true
			g.WLANs = append(g.WLANs, key)
		}
	}
	for _, n := range indices(cfg, "ipset") {
		p := "ipset." + n + "."
		var vals []string
		for _, e := range indices(cfg, "ipset."+n+".entry") {
			if v := cfg[p+"entry."+e+".value"]; v != "" {
				vals = append(vals, v)
			}
		}
		switch cfg[p+"name"] {
		case "guest_restricted":
			g.Restricted = vals
		case "guest_pre_allow":
			g.PreAllow = vals
		}
	}
	if cfg["redirector.status"] == "enabled" && cfg["redirector.url"] != "" {
		if u, err := url.Parse(cfg["redirector.url"]); err == nil && u.Hostname() != "" {
			g.Portal, g.PortalURL, g.PortalHost = true, cfg["redirector.url"], u.Hostname()
		}
	}
	if len(g.WLANs) > 0 && len(g.Restricted) == 0 {
		// the controller's default (RFC1918 + multicast)
		g.Restricted = []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "224.0.0.0/4"}
	}
	return g
}

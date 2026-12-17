// SPDX-License-Identifier: GPL-2.0-or-later

package openwrt

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
)

// The inform reports scans independently of 802.11k publication.
// Only a standalone AP with an explicit local opt-in can publish neighbors.

// Neighbor is one sibling BSS.
type Neighbor struct {
	BSSID, SSID string
	Freq        int
	Channel     int
	Band        string // ng / na / 6e
}

// opClass: the global operating class for a 20 MHz channel (IEEE 802.11
// Annex E, table E-4).
func opClass(freq, ch int) int {
	if ch <= 0 || freqChannel(freq) != ch {
		return 0
	}
	switch primaryBand(freq) {
	case "6e":
		if freq == 5935 {
			return 136
		}
		return 131
	case "ng":
		if ch == 14 {
			return 82
		}
		return 81
	}
	switch {
	case ch >= 36 && ch <= 48 && ch%4 == 0:
		return 115
	case ch >= 52 && ch <= 64 && ch%4 == 0:
		return 118
	case ch >= 100 && ch <= 144 && ch%4 == 0:
		return 121
	case ch >= 149 && ch <= 177 && (ch-149)%4 == 0:
		return 125
	}
	return 0
}

// NeighborElement: the Neighbor Report element body hostapd wants as hex:
// BSSID, BSSID information (reachable, security, key scope, QoS/APSD/RRM,
// band capabilities), operating class, primary channel and PHY type.
func NeighborElement(n Neighbor) (string, error) {
	mac := strings.ReplaceAll(n.BSSID, ":", "")
	b, err := hex.DecodeString(mac)
	if err != nil || len(b) != 6 {
		return "", fmt.Errorf("bad bssid %q", n.BSSID)
	}
	oc := opClass(n.Freq, n.Channel)
	if oc == 0 || (n.Band != "" && n.Band != primaryBand(n.Freq)) {
		return "", fmt.Errorf("no operating class for %d MHz ch %d", n.Freq, n.Channel)
	}
	info := uint32(0x3 | 0x4 | 0x8 | 0x20 | 0x80) // reachable, security, key scope, QoS, RRM
	var phy byte
	switch primaryBand(n.Freq) {
	case "ng":
		info |= 1 << 11 // HT
		phy = 7
	case "na":
		info |= 1<<11 | 1<<12 // HT and VHT
		phy = 9
	case "6e":
		info |= 1 << 14 // HE, no legacy HT/VHT capabilities
		phy = 14
	}
	el := append(b, byte(info), byte(info>>8), byte(info>>16), byte(info>>24), byte(oc), byte(n.Channel), phy)
	return hex.EncodeToString(el), nil
}

// A registered usteer object or an installed but restarting service owns
// the whole list. Check on the target, including for remote AP clients.
// An unavailable bus or absent hostapd object cannot grant write access.
const neighborGuard = `
if [ -e /etc/init.d/usteer ] || [ -e /etc/config/usteer ] || command -v usteer >/dev/null 2>&1 || pidof usteer >/dev/null 2>&1; then
	exit 0
fi
objects=$(ubus list) || exit 1
found=0
set -f
for object in $objects; do
	case "$object" in
		usteer|usteer.*) exit 0 ;;
		"$ap") found=1 ;;
	esac
done
[ "$found" = 1 ] || exit 1
`

// SyncNeighbors is for explicit single-writer operation only. hostapd
// replaces the whole list. Never remove or change an existing peer, even
// if a scan missed it or another service published a richer report.
func (cl *Client) SyncNeighbors(iface string, nbrs []Neighbor) (bool, error) {
	if !ifaceSafe(iface) {
		return false, fmt.Errorf("rrm: bad interface %q", iface)
	}
	if len(nbrs) == 0 {
		return false, nil
	}
	guard := "ap=hostapd." + iface + "\n" + neighborGuard
	out, err := cl.Run(guard + `ubus call "$ap" rrm_nr_get_own || exit 1
echo @@
ubus call "$ap" rrm_nr_list`)
	if err != nil {
		return false, fmt.Errorf("rrm %s: %w", iface, err)
	}
	if len(out) == 0 {
		return false, nil // another manager owns it
	}
	ownJS, curJS, ok := strings.Cut(string(out), "\n@@\n")
	var own struct{ Value []string }
	var cur struct{ List [][]string }
	if !ok || json.Unmarshal([]byte(ownJS), &own) != nil || len(own.Value) != 3 ||
		json.Unmarshal([]byte(curJS), &cur) != nil || cur.List == nil {
		return false, fmt.Errorf("rrm %s: invalid hostapd neighbor response", iface)
	}
	want := [][]string{own.Value}
	peers := map[string][]string{strings.ToLower(own.Value[0]): own.Value}
	for _, n := range nbrs {
		el, err := NeighborElement(n)
		if err != nil {
			return false, err
		}
		mac := strings.ToLower(n.BSSID)
		if _, exists := peers[mac]; exists {
			continue
		}
		peers[mac] = []string{mac, n.SSID, el}
		want = append(want, peers[mac])
	}
	missing := len(want) - 1
	for _, e := range cur.List {
		if len(e) != 3 || !slices.Equal(e, peers[strings.ToLower(e[0])]) {
			return false, nil // foreign or conflicting peer
		}
		if !strings.EqualFold(e[0], own.Value[0]) {
			missing--
		}
	}
	if missing <= 0 {
		return false, nil
	}
	sort.Slice(want[1:], func(i, j int) bool { return want[1+i][0] < want[1+j][0] })
	js, err := json.Marshal(map[string]any{"list": want})
	if err != nil {
		return false, err
	}
	// Recheck ownership and snapshot immediately before the bulk write.
	// No atomic compare-and-set exists, so shared ownership is unsupported.
	out, err = cl.Run(guard + `local_entry=$(ubus call "$ap" rrm_nr_get_own) || exit 1
[ "$local_entry" = ` + shQuote(strings.TrimRight(ownJS, "\n")) + ` ] || exit 0
current=$(ubus call "$ap" rrm_nr_list) || exit 1
[ "$current" = ` + shQuote(strings.TrimRight(curJS, "\n")) + ` ] || exit 0
ubus call "$ap" rrm_nr_set ` + shQuote(string(js)) + ` >/dev/null && echo updated`)
	if err != nil {
		return false, fmt.Errorf("rrm_nr_set %s: %w", iface, err)
	}
	return strings.TrimSpace(string(out)) == "updated", nil
}

// Siblings: BSSes on ssid that belong to another UniFi device on the LAN.
func Siblings(results []ScanResult, ssid string, own map[string]bool, neigh map[string]string) []Neighbor {
	var nb []Neighbor
	seen := map[string]bool{}
	for _, r := range results {
		for _, b := range r.BSS {
			if !b.onBand(r.Band) || b.SSID != ssid || own[b.BSSID] || seen[b.BSSID] || parentDevice(b.BSSID, neigh) == "" {
				continue
			}
			seen[b.BSSID] = true
			nb = append(nb, Neighbor{BSSID: b.BSSID, SSID: b.SSID, Freq: b.Freq, Channel: b.Channel, Band: r.Band})
		}
	}
	sort.Slice(nb, func(i, j int) bool { return nb[i].BSSID < nb[j].BSSID })
	return nb
}

// OwnOtherBands: this AP's own BSSes with the same SSID on its other radios
// (a client on 2.4 GHz learns about the 5 GHz BSS of the same AP).
func OwnOtherBands(s *Snapshot, ssid, iface string) []Neighbor {
	var nb []Neighbor
	for _, r := range s.Radios {
		mine := false
		for _, v := range r.VAPs {
			if v.Iface == iface {
				mine = true
			}
		}
		freq := channelFreq(r.Channel, r.Band)
		if mine || opClass(freq, r.Channel) == 0 {
			continue
		}
		for _, v := range r.VAPs {
			if v.Mode == "Master" && v.SSID == ssid && v.BSSID != "" {
				nb = append(nb, Neighbor{BSSID: v.BSSID, SSID: ssid, Freq: freq, Channel: r.Channel, Band: r.Band})
			}
		}
	}
	return nb
}

// PeerFT tells which fast-roaming key types the other APs of a WLAN lack.
type PeerFT struct {
	LackPSK bool // an AP offers WPA2 (PSK) without FT-PSK
	LackSAE bool // an AP offers WPA3 (SAE) without FT-SAE
}

// SiblingFT looks at the BSSes on ssid that belong to another device on the
// LAN (as Siblings does) and reports what they do not offer. A client that
// used a fast-roaming key type on this AP and then joined an AP without it
// by a normal login can try a fast roam back with keys that are no longer
// good, and is refused once. So this AP offers only what its siblings do.
func SiblingFT(results []ScanResult, ssid string, own map[string]bool, neigh map[string]string) PeerFT {
	var p PeerFT
	for _, r := range results {
		for _, b := range r.BSS {
			if b.SSID != ssid || own[b.BSSID] || len(b.AKMs) == 0 || parentDevice(b.BSSID, neigh) == "" {
				continue
			}
			has := map[string]bool{}
			for _, a := range b.AKMs {
				has[a] = true
			}
			if has["PSK"] && !has["FT/PSK"] {
				p.LackPSK = true
			}
			if has["SAE"] && !has["FT/SAE"] {
				p.LackSAE = true
			}
		}
	}
	return p
}
